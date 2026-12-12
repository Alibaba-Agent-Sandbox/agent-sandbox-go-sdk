package sandbox

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

type recipeBuildUpload struct {
	Source, Hash string
	Force        bool
	destination  string
	context      RecipeOptions
	options      RecipeCopyOptions
}

func (b TemplateBuildConfig) prepareBuildRecipe() (portableRecipe, []recipeBuildUpload, error) {
	recipe, err := b.recipeInstructions()
	if err != nil {
		return recipe, nil, err
	}
	var uploads []recipeBuildUpload
	for i, step := range recipe.Steps {
		if step.Type != "COPY" {
			continue
		}
		opt := b.recipe.copies[i]
		u := recipeBuildUpload{Source: step.Args[0], destination: step.Args[1], Force: pointerValue(opt.ForceUpload), context: b.recipe.options, options: opt}
		if u.Hash, err = u.hashAndWrite(nil); err != nil {
			return recipe, nil, err
		}
		recipe.Steps[i].FilesHash = u.Hash
		uploads = append(uploads, u)
	}
	return recipe, uploads, nil
}

func (u recipeBuildUpload) files(root *os.Root) ([]string, error) {
	ignore := slices.Clone(u.context.FileIgnorePatterns)
	raw, err := root.ReadFile(".dockerignore")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if s := strings.TrimSpace(line); s != "" && !strings.HasPrefix(s, "#") {
			ignore = append(ignore, s)
		}
	}
	files := map[string]struct{}{}
	// Upstream selects the source glob, then recursively includes entries of any matched directory.
	matches, err := doublestar.Glob(root.FS(), filepath.ToSlash(filepath.Clean(u.Source)), doublestar.WithNoFollow())
	if err != nil {
		return nil, err
	}
	include := func(name string) (bool, error) {
		for _, pattern := range ignore {
			matches, err := doublestar.Match(pattern, name)
			if err != nil || matches {
				return false, err
			}
		}
		files[name] = struct{}{}
		return true, nil
	}
	for _, name := range matches {
		keep, err := include(name)
		if err != nil {
			return nil, err
		}
		if !keep {
			continue
		}
		info, err := root.Stat(filepath.FromSlash(name))
		if err != nil || !info.IsDir() {
			continue
		} // A dangling symlink is still an archive member.
		children, err := doublestar.Glob(root.FS(), path.Join(name, "**", "*"), doublestar.WithNoFollow())
		if err != nil {
			return nil, err
		}
		for _, child := range children {
			if _, err := include(child); err != nil {
				return nil, err
			}
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("sandbox: no files matched COPY source %q", u.Source)
	}
	return slices.Sorted(maps.Keys(files)), nil
}

func (u recipeBuildUpload) hashAndWrite(archive *tar.Writer) (string, error) {
	context := u.context.FileContextPath
	if context == "" {
		context = "."
	}
	root, err := os.OpenRoot(context)
	if err != nil {
		return "", err
	}
	defer root.Close()
	files, err := u.files(root)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	fmt.Fprintf(hash, "COPY %s %s", u.Source, u.destination)
	for _, name := range files {
		local := filepath.FromSlash(name)
		info, err := root.Lstat(local)
		if err != nil {
			return "", err
		}
		link := ""
		if info.Mode()&os.ModeSymlink != 0 {
			if pointerValue(u.options.ResolveSymlinks) {
				if target, err := root.Stat(local); err == nil && (target.IsDir() || target.Mode().IsRegular()) {
					info = target
				}
			}
			if info.Mode()&os.ModeSymlink != 0 {
				link, err = root.Readlink(local)
				if err != nil {
					return "", err
				}
			}
		}
		header, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return "", err
		}
		header.Name = name
		mode := header.Mode
		switch header.Typeflag {
		case tar.TypeReg:
			mode |= 0100000
		case tar.TypeDir:
			mode |= 0040000
		case tar.TypeSymlink:
			mode |= 0120000
		case tar.TypeChar:
			mode |= 0020000
		case tar.TypeBlock:
			mode |= 0060000
		case tar.TypeFifo:
			mode |= 0010000
		}
		fmt.Fprintf(hash, "%s%d%d", local, mode, info.Size())
		if archive != nil {
			if err = archive.WriteHeader(header); err != nil {
				return "", err
			}
		}
		if header.Typeflag == tar.TypeSymlink {
			io.WriteString(hash, link)
		} else if header.Typeflag == tar.TypeReg {
			file, err := root.Open(local)
			if err != nil {
				return "", err
			}
			var writer io.Writer = hash
			if archive != nil {
				writer = io.MultiWriter(hash, archive)
			}
			_, err = io.Copy(writer, file)
			file.Close()
			if err != nil {
				return "", err
			}
		}
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

type recipeArchive struct{ *os.File }

func (a recipeArchive) Close() error {
	return errors.Join(a.File.Close(), os.Remove(a.Name()))
}

// archive checks that the archive's file content and metadata still have the requested cache hash.
func (u recipeBuildUpload) archive() (io.ReadSeekCloser, int64, error) {
	file, err := os.CreateTemp("", "sandbox-build-*.tar")
	if err != nil {
		return nil, 0, err
	}
	out := recipeArchive{file}
	var writer io.Writer = file
	var compressed *gzip.Writer
	if overrideValue(u.options.Gzip, true) {
		compressed = gzip.NewWriter(file)
		writer = compressed
	}
	tarfile := tar.NewWriter(writer)
	hash, err := u.hashAndWrite(tarfile)
	err = errors.Join(err, tarfile.Close())
	if compressed != nil {
		err = errors.Join(err, compressed.Close())
	}
	if err == nil && hash != u.Hash {
		err = errors.New("sandbox: COPY files changed after the build cache check")
	}
	if err != nil {
		out.Close()
		return nil, 0, err
	}
	size, err := file.Seek(0, io.SeekCurrent)
	if err == nil {
		_, err = file.Seek(0, io.SeekStart)
	}
	if err != nil {
		out.Close()
		return nil, 0, err
	}
	return out, size, nil
}
