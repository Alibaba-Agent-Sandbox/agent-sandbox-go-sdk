package sandbox

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd"
	fs "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/filesystem"
	"golang.org/x/text/encoding/ianaindex"
	"golang.org/x/text/encoding/unicode"
)

// Files accesses files in the remote sandbox. Paths are interpreted by envd.
type Files struct {
	r   *Runtime
	rpc *envd.Filesystem
}

// ReadOptions controls the user and compression of a remote download.
type ReadOptions struct {
	Format            ReadFormat
	User              *string
	Gzip              bool
	StreamIdleTimeout *time.Duration
}

// WriteOptions controls upload encoding. OctetStream defaults to true for readers on envd 0.5.7+.
type WriteOptions struct {
	User        *string
	OctetStream *bool
	Gzip        bool
	Metadata    map[string]string
}

// FileOptions sets the sandbox user for a filesystem operation.
type FileOptions struct{ User *string }

// ListOptions configures a directory listing. Depth defaults to one.
type ListOptions struct {
	User  *string
	Depth Optional[uint32]
}

// WatchOptions selects the directory events reported by envd.
type WatchOptions struct {
	Timeout, RequestTimeout *time.Duration
	OnEvent                 func(FilesystemEvent) error
	OnExit                  func(error)

	User                                        *string
	Recursive, IncludeEntry, AllowNetworkMounts bool
}

// WriteEntry pairs a remote path with string, []byte or io.Reader content.
type WriteEntry struct {
	Path string
	Data any
}

// FileType is an envd file, directory, or symbolic link.
type FileType string

const (
	FileRegular   FileType = "file"
	FileDirectory FileType = "dir"
	FileSymlink   FileType = "symlink"
)

// WriteInfo is one upload receipt. The service can omit Type and Metadata.
type WriteInfo struct {
	Name     string            `json:"name"`
	Path     string            `json:"path"`
	Type     *FileType         `json:"type,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// EntryInfo is the result of inspecting a file or directory.
type EntryInfo struct {
	WriteInfo
	Size                      int64
	Mode                      uint32
	Permissions, Owner, Group string
	ModifiedTime              time.Time
	SymlinkTarget             *string
}

// FilesystemEvent describes one event since the previous watcher poll.
type FilesystemEvent struct {
	Name  string
	Type  string
	Entry *EntryInfo
}

func fileUser(opts *FileOptions) *string {
	if opts == nil {
		return nil
	}
	return opts.User
}
func fileParams(r *Runtime, path string, user *string) url.Values {
	q := url.Values{}
	if path != "" {
		q.Set("path", path)
	}
	if name := r.userOrDefault(user); name != "" {
		q.Set("username", name)
	}
	return q
}

// ReadFormat selects the result field that Files.Read populates.
type ReadFormat string

const (
	ReadText      ReadFormat = "text"
	ReadBinary    ReadFormat = "bytes"
	ReadStreaming ReadFormat = "stream"
)

// ReadResult contains the requested file representation. Close Stream when finished.
type ReadResult struct {
	Text   string
	Bytes  []byte
	Stream io.ReadCloser
}

// Read returns text by default. Choose ReadBinary or ReadStreaming for exact bytes.
func (f *Files) Read(ctx context.Context, path string, options *ReadOptions) (ReadResult, error) {
	var result ReadResult
	var format ReadFormat
	if options != nil {
		format = options.Format
	}
	if format == ReadStreaming {
		var err error
		result.Stream, err = f.readStream(ctx, path, options)
		return result, err
	}
	if format != "" && format != ReadText && format != ReadBinary {
		return result, fmt.Errorf("unsupported file format %q", format)
	}
	ctx, cancel := envd.RequestContext(ctx, f.r.requestTimeout)
	defer cancel()
	reader, contentType, err := f.openRead(ctx, path, options)
	if err != nil {
		return result, err
	}
	defer reader.Close()
	if format == ReadBinary {
		result.Bytes, err = io.ReadAll(reader)
		return result, err
	}
	raw, err := decodeEnvdText(reader, contentType)
	result.Text = string(raw)
	return result, err
}

func decodeEnvdText(reader io.Reader, contentType string) ([]byte, error) {
	decoder := unicode.UTF8.NewDecoder()
	if _, attrs, err := mime.ParseMediaType(contentType); err == nil && attrs["charset"] != "" {
		if isUTF7(attrs["charset"]) {
			data, err := io.ReadAll(reader)
			if err != nil {
				return nil, err
			}
			return decodeUTF7(data, true)
		}
		if enc, err := ianaindex.MIME.Encoding(attrs["charset"]); err == nil && enc != nil {
			decoder = enc.NewDecoder()
		}
	}
	return io.ReadAll(decoder.Reader(reader))
}

func (f *Files) readStream(ctx context.Context, path string, options *ReadOptions) (io.ReadCloser, error) {
	if options == nil {
		options = &ReadOptions{}
	}
	transfer, cancel := envd.StreamContext(ctx)
	limit := options.StreamIdleTimeout
	if limit != nil {
		copyOfLimit := *limit
		limit = &copyOfLimit
	}
	reader, err := waitForIO(limit, cancel, func() (io.ReadCloser, error) { r, _, err := f.openRead(transfer, path, options); return r, err })
	if err != nil {
		cancel()
		if reader != nil {
			_ = reader.Close()
		}
		return nil, err
	}
	return &fileDownload{ReadCloser: reader, cancel: cancel, idle: limit}, nil
}

type fileDownload struct {
	io.ReadCloser
	cancel context.CancelFunc
	idle   *time.Duration
}

func (d *fileDownload) Read(b []byte) (int, error) {
	n, err := waitForIO(d.idle, d.cancel, func() (int, error) { return d.ReadCloser.Read(b) })
	if err != nil {
		_ = d.Close()
	}
	return n, err
}
func (d *fileDownload) Close() error { d.cancel(); return d.ReadCloser.Close() }

func (f *Files) openRead(ctx context.Context, path string, options *ReadOptions) (io.ReadCloser, string, error) {
	if err := f.r.available(); err != nil {
		return nil, "", err
	}
	if options == nil {
		options = &ReadOptions{}
	}
	q := fileParams(f.r, path, options.User)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.r.origin+"/files?"+q.Encode(), nil)
	if err != nil {
		return nil, "", err
	}
	f.r.headers(req.Header)
	if options.Gzip {
		req.Header.Set("Accept-Encoding", "gzip")
	} else {
		req.Header.Set("Accept-Encoding", "identity")
	}
	resp, err := f.r.http.Do(req)
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return nil, "", envdHTTPError(resp, "download")
	}
	if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		reader, err := gzip.NewReader(resp.Body)
		if err != nil {
			resp.Body.Close()
			return nil, "", err
		}
		return &gzipDownload{reader, resp.Body}, resp.Header.Get("Content-Type"), nil
	}
	return resp.Body, resp.Header.Get("Content-Type"), nil
}

type gzipDownload struct {
	*gzip.Reader
	body io.Closer
}

func (g *gzipDownload) Close() error { return errors.Join(g.Reader.Close(), g.body.Close()) }

var metadataKey = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]+$")

func uploadHeaders(meta map[string]string) (http.Header, error) {
	h := make(http.Header)
	for k, v := range meta {
		if !metadataKey.MatchString(k) {
			return nil, errors.New("file metadata keys must be HTTP header tokens")
		}
		for _, c := range v {
			if c < 0x20 || c > 0x7e {
				return nil, errors.New("file metadata values must be printable ASCII")
			}
		}
		name := http.CanonicalHeaderKey("X-Metadata-" + k)
		if _, exists := h[name]; exists {
			return nil, errors.New("file metadata contains duplicate case-insensitive keys")
		}
		h.Set(name, v)
	}
	return h, nil
}

// Write uploads string, []byte or io.Reader content and returns the file receipt.
// Strings are literal text. Use os.Open to upload a local file.
func (f *Files) Write(ctx context.Context, path string, data any, options *WriteOptions) (WriteInfo, error) {
	rows, err := f.WriteFiles(ctx, []WriteEntry{{path, data}}, options)
	if err != nil {
		return WriteInfo{}, err
	}
	return rows[0], nil
}

// WriteFiles uploads the inputs in order. When files require separate requests,
// it returns completed uploads with the first error.
func (f *Files) WriteFiles(ctx context.Context, files []WriteEntry, options *WriteOptions) ([]WriteInfo, error) {
	if err := f.r.available(); err != nil {
		return nil, err
	}
	if options == nil {
		options = &WriteOptions{}
	}
	if len(files) == 0 {
		return []WriteInfo{}, nil
	}
	readers := make([]io.Reader, len(files))
	hasStream := false
	for i, file := range files {
		if file.Path == "" {
			return nil, errors.New("each upload requires a remote path")
		}
		switch content := file.Data.(type) {
		case string:
			readers[i] = strings.NewReader(content)
		case []byte:
			readers[i] = bytes.NewReader(content)
		case io.Reader:
			readers[i] = content
			hasStream = true
		default:
			return nil, fmt.Errorf("file content must be string, []byte or io.Reader, got %T", file.Data)
		}
	}
	h, err := uploadHeaders(options.Metadata)
	if err != nil {
		return nil, err
	}
	if len(h) > 0 {
		if err := f.r.require("upload metadata", "0.6.2"); err != nil {
			return nil, err
		}
	}
	result := make([]WriteInfo, 0, len(files))
	octet := hasStream
	if options.OctetStream != nil {
		octet = *options.OctetStream
	}
	octet = octet || options.Gzip
	if octet && f.r.supports("0.5.7") {
		h.Set("Content-Type", "application/octet-stream")
		if options.Gzip {
			h.Set("Content-Encoding", "gzip")
		}
		for i, file := range files {
			reader := readers[i]
			body := io.NopCloser(reader)
			if options.Gzip {
				body = pipeUpload(func(w io.Writer) error {
					gz := gzip.NewWriter(w)
					if _, err := io.Copy(gz, reader); err != nil {
						return err
					}
					return gz.Close()
				})
			}
			_, streaming := file.Data.(io.Reader)
			rows, err := f.upload(ctx, fileParams(f.r, file.Path, options.User), h, body, 1, streaming)
			if err != nil {
				return result, err
			}
			result = append(result, rows...)
		}
		return result, nil
	}
	// With several parts envd must infer each path from its MIME filename.
	// A literal CR/LF cannot appear in that header, and a percent-encoded name
	// could be a different POSIX path. Use the explicit path query in this case.
	if len(files) > 1 && slices.ContainsFunc(files, func(file WriteEntry) bool {
		return strings.ContainsAny(file.Path, "\r\n")
	}) {
		for i := range files {
			_, streaming := files[i].Data.(io.Reader)
			rows, err := f.uploadMultipart(ctx, files[i:i+1], readers[i:i+1], h, options.User, streaming)
			if err != nil {
				return result, err
			}
			result = append(result, rows...)
		}
		return result, nil
	}
	return f.uploadMultipart(ctx, files, readers, h, options.User, hasStream)
}

var multipartLineBreaks = strings.NewReplacer("\r", "%0D", "\n", "%0A")

func (f *Files) uploadMultipart(ctx context.Context, files []WriteEntry, readers []io.Reader, h http.Header, user *string, streaming bool) ([]WriteInfo, error) {
	path := ""
	if len(files) == 1 {
		path = files[0].Path
	}
	input, output := io.Pipe()
	writer := multipart.NewWriter(output)
	h.Set("Content-Type", writer.FormDataContentType())
	go func() {
		err := func() error {
			for i, f := range files {
				part, err := writer.CreateFormFile("file", multipartLineBreaks.Replace(f.Path))
				if err != nil {
					return err
				}
				if _, err = io.Copy(part, readers[i]); err != nil {
					return err
				}
			}
			return writer.Close()
		}()
		output.CloseWithError(err)
	}()
	return f.upload(ctx, fileParams(f.r, path, user), h, input, len(files), streaming)
}
func pipeUpload(fn func(io.Writer) error) io.ReadCloser {
	input, output := io.Pipe()
	go func() { output.CloseWithError(fn(output)) }()
	return input
}
func (f *Files) upload(ctx context.Context, query url.Values, headers http.Header, body io.ReadCloser, count int, streaming bool) ([]WriteInfo, error) {
	defer body.Close()
	var cancel context.CancelFunc
	if streaming {
		// A timeout set via the SDK applies to buffered requests. Streaming
		// uploads remain bounded by the caller's own context or HTTP client.
		ctx, cancel = context.WithCancel(ctx)
	} else {
		ctx, cancel = envd.RequestContext(ctx, f.r.requestTimeout)
	}
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.r.origin+"/files?"+query.Encode(), body)
	if err != nil {
		return nil, err
	}
	req.Header = headers.Clone()
	f.r.headers(req.Header)
	resp, err := f.r.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, envdHTTPError(resp, "upload")
	}
	var wire []map[string]json.RawMessage
	if err = json.NewDecoder(resp.Body).Decode(&wire); err != nil {
		return nil, err
	}
	if len(wire) != count {
		return nil, fmt.Errorf("envd returned %d file receipts for %d uploads", len(wire), count)
	}
	rows := make([]WriteInfo, len(wire))
	for i, raw := range wire {
		row, err := parseWriteInfo(raw, true)
		if err != nil {
			return nil, err
		}
		rows[i] = row
	}
	return rows, nil
}

// WriteInfoFromMap decodes one /files upload receipt without contacting envd.
func WriteInfoFromMap(payload map[string]any) (WriteInfo, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return WriteInfo{}, err
	}
	var raw map[string]json.RawMessage
	if err = json.Unmarshal(encoded, &raw); err != nil {
		return WriteInfo{}, err
	}
	return parseWriteInfo(raw, false)
}

func parseWriteInfo(raw map[string]json.RawMessage, hosted bool) (WriteInfo, error) {
	var row WriteInfo
	if err := json.Unmarshal(raw["name"], &row.Name); err != nil || hosted && row.Name == "" {
		return row, errors.New("envd file receipt is missing its name")
	}
	if err := json.Unmarshal(raw["path"], &row.Path); err != nil || hosted && row.Path == "" {
		return row, errors.New("envd file receipt is missing its path")
	}
	if data := raw["metadata"]; data != nil {
		if err := json.Unmarshal(data, &row.Metadata); err != nil {
			return row, err
		}
		if len(row.Metadata) == 0 {
			row.Metadata = nil
		}
	}
	kind := string(raw["type"])
	// Some hosted envds return the numeric protobuf enum over the HTTP API.
	// The fixed E2B public dict helper only recognizes 'file' and 'dir'.
	var typ FileType
	switch {
	case kind == `"file"` || hosted && kind == "1":
		typ = FileRegular
	case kind == `"dir"` || hosted && kind == "2":
		typ = FileDirectory
	default:
		return row, nil
	}
	row.Type = &typ
	return row, nil
}

func entry(v *fs.EntryInfo) EntryInfo {
	if v == nil {
		v = &fs.EntryInfo{}
	}
	out := EntryInfo{WriteInfo: WriteInfo{Name: v.Name, Path: v.Path, Metadata: v.Metadata}, Size: v.Size, Mode: v.Mode, Permissions: v.Permissions, Owner: v.Owner, Group: v.Group, ModifiedTime: v.GetModifiedTime().AsTime(), SymlinkTarget: v.SymlinkTarget}
	var kind FileType
	switch v.Type {
	case fs.FileType_FILE_TYPE_FILE:
		kind = FileRegular
	case fs.FileType_FILE_TYPE_DIRECTORY:
		kind = FileDirectory
	case fs.FileType_FILE_TYPE_SYMLINK:
		kind = FileSymlink
	}
	if kind != "" {
		out.Type = &kind
	}
	return out
}

// List returns entries at the requested depth.
func (f *Files) List(ctx context.Context, path string, options *ListOptions) ([]EntryInfo, error) {
	if err := f.r.available(); err != nil {
		return nil, err
	}
	if options == nil {
		options = &ListOptions{}
	}
	depth := uint32(1)
	if options.Depth.IsNull() {
		depth = 0
	} else if stated, ok := options.Depth.Get(); ok {
		depth = stated
		if depth == 0 {
			return nil, errors.New("depth must be at least one")
		}
	}
	resp, err := f.rpc.ListDir(ctx, dataRequest(f.r, &fs.ListDirRequest{Path: path, Depth: depth}, options.User, true, false))
	if err != nil {
		return nil, err
	}
	rows := make([]EntryInfo, 0, len(resp.Msg.Entries))
	for _, v := range resp.Msg.Entries {
		e := entry(v)
		if e.Type != nil {
			rows = append(rows, e)
		}
	}
	return rows, nil
}

// GetInfo reads a filesystem entry's metadata.
func (f *Files) GetInfo(ctx context.Context, path string, options *FileOptions) (EntryInfo, error) {
	if err := f.r.available(); err != nil {
		return EntryInfo{}, err
	}
	resp, err := f.rpc.Stat(ctx, dataRequest(f.r, &fs.StatRequest{Path: path}, fileUser(options), true, false))
	if err != nil {
		return EntryInfo{}, err
	}
	return entry(resp.Msg.Entry), nil
}

// Exists returns false only when the path is absent.
func (f *Files) Exists(ctx context.Context, path string, options *FileOptions) (bool, error) {
	if err := f.r.available(); err != nil {
		return false, err
	}
	_, err := f.rpc.Stat(ctx, dataRequest(f.r, &fs.StatRequest{Path: path}, fileUser(options), true, false))
	if connect.CodeOf(err) == connect.CodeNotFound {
		return false, nil
	}
	return err == nil, err
}

// MakeDir creates a directory and its parents. AlreadyExists returns false.
func (f *Files) MakeDir(ctx context.Context, path string, options *FileOptions) (bool, error) {
	if err := f.r.available(); err != nil {
		return false, err
	}
	_, err := f.rpc.MakeDir(ctx, dataRequest(f.r, &fs.MakeDirRequest{Path: path}, fileUser(options), true, false))
	if connect.CodeOf(err) == connect.CodeAlreadyExists {
		return false, nil
	}
	return err == nil, err
}

// Remove deletes a remote file or directory.
func (f *Files) Remove(ctx context.Context, path string, options *FileOptions) error {
	if err := f.r.available(); err != nil {
		return err
	}
	_, err := f.rpc.Remove(ctx, dataRequest(f.r, &fs.RemoveRequest{Path: path}, fileUser(options), true, false))
	return err
}

// Rename moves an entry and returns its new location.
func (f *Files) Rename(ctx context.Context, oldPath, newPath string, options *FileOptions) (EntryInfo, error) {
	if err := f.r.available(); err != nil {
		return EntryInfo{}, err
	}
	resp, err := f.rpc.Move(ctx, dataRequest(f.r, &fs.MoveRequest{Source: oldPath, Destination: newPath}, fileUser(options), true, false))
	if err != nil {
		return EntryInfo{}, err
	}
	return entry(resp.Msg.Entry), nil
}

// WatchHandle owns one remote polling watcher. Stop it when finished.
type WatchHandle struct {
	stream   *watchStream
	files    *Files
	id, user string
	mu       sync.Mutex
	stopped  bool
}

func (f *Files) watchOptions(options *WatchOptions) error {
	if err := f.r.available(); err != nil {
		return err
	}
	for _, g := range []struct {
		set           bool
		name, version string
	}{{options.Recursive, "recursive", "0.1.4"}, {options.IncludeEntry, "include_entry", "0.6.3"}, {options.AllowNetworkMounts, "allow_network_mounts", "0.6.4"}} {
		if g.set {
			if err := f.r.require(g.name, g.version); err != nil {
				return err
			}
		}
	}
	return nil
}

// WatchDir creates a remote watcher and returns after receiving its ID.
func (f *Files) WatchDir(ctx context.Context, path string, options *WatchOptions) (*WatchHandle, error) {
	if options == nil {
		options = &WatchOptions{}
	}
	if err := f.watchOptions(options); err != nil {
		return nil, err
	}
	if options.OnEvent != nil {
		stream, err := f.watchStream(ctx, path, options)
		if err != nil {
			return nil, err
		}
		return &WatchHandle{stream: stream}, nil
	}
	if options.OnExit != nil || options.Timeout != nil {
		return nil, errors.New("OnEvent is required for a pushed directory watch")
	}
	if options.RequestTimeout != nil {
		var err error
		ctx, err = WithRequestTimeout(ctx, *options.RequestTimeout)
		if err != nil {
			return nil, err
		}
	}
	resp, err := f.rpc.CreateWatcher(ctx, dataRequest(f.r, &fs.CreateWatcherRequest{Path: path, Recursive: options.Recursive, IncludeEntry: options.IncludeEntry, AllowNetworkMounts: options.AllowNetworkMounts}, options.User, true, true))
	if err != nil {
		return nil, err
	}
	if resp.Msg.WatcherId == "" {
		return nil, errors.New("envd response omitted the directory watcher ID")
	}
	return &WatchHandle{files: f, id: resp.Msg.WatcherId, user: f.r.userOrDefault(options.User)}, nil
}

// GetNewEvents returns events since the previous poll.
func (h *WatchHandle) GetNewEvents(ctx context.Context) ([]FilesystemEvent, error) {
	if h.stream != nil {
		return nil, errors.New("OnEvent consumes this watch")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stopped {
		return nil, errors.New("watcher is stopped")
	}
	resp, err := h.files.rpc.GetWatcherEvents(ctx, dataRequest(h.files.r, &fs.GetWatcherEventsRequest{WatcherId: h.id}, &h.user, true, false))
	if err != nil {
		return nil, err
	}
	out := make([]FilesystemEvent, 0, len(resp.Msg.Events))
	for _, e := range resp.Msg.Events {
		if event, ok := watchEvent(e); ok {
			out = append(out, event)
		}
	}
	return out, nil
}

func watchEvent(e *fs.FilesystemEvent) (FilesystemEvent, bool) {
	if e == nil || e.Type < fs.EventType_EVENT_TYPE_CREATE || e.Type > fs.EventType_EVENT_TYPE_CHMOD {
		return FilesystemEvent{}, false
	}
	result := FilesystemEvent{Name: e.Name, Type: strings.ToLower(strings.TrimPrefix(e.Type.String(), "EVENT_TYPE_"))}
	if e.Entry != nil {
		info := entry(e.Entry)
		result.Entry = &info
	}
	return result, true
}

// Stop removes this watcher. If removal fails, the handle can be used to retry it.
func (h *WatchHandle) Stop(ctx context.Context) error {
	if h.stream != nil {
		return h.stream.close()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stopped {
		return nil
	}
	_, err := h.files.rpc.RemoveWatcher(ctx, dataRequest(h.files.r, &fs.RemoveWatcherRequest{WatcherId: h.id}, &h.user, true, false))
	if err == nil {
		h.stopped = true
	}
	return err
}
