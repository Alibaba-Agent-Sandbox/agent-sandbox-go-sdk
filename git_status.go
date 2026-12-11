package sandbox

import (
	"context"
	"strconv"
	"strings"
)

// GitFileStatus reports the index and working-tree status of a path.
type GitFileStatus struct {
	Name, Status, IndexStatus, WorkingTreeStatus string
	Staged                                       bool
	RenamedFrom                                  *string
}

// GitStatus is the parsed porcelain status of the repository.
type GitStatus struct {
	CurrentBranch, Upstream *string
	Ahead, Behind           int
	Detached                bool
	FileStatus              []GitFileStatus
}

func (s GitStatus) IsClean() bool      { return len(s.FileStatus) == 0 }
func (s GitStatus) HasChanges() bool   { return !s.IsClean() }
func (s GitStatus) HasStaged() bool    { return s.StagedCount() > 0 }
func (s GitStatus) HasUntracked() bool { return s.UntrackedCount() > 0 }
func (s GitStatus) HasConflicts() bool { return s.ConflictCount() > 0 }
func (s GitStatus) TotalCount() int    { return len(s.FileStatus) }
func (s GitStatus) StagedCount() int {
	n := 0
	for _, item := range s.FileStatus {
		if item.Staged {
			n++
		}
	}
	return n
}
func (s GitStatus) UnstagedCount() int { return s.TotalCount() - s.StagedCount() }
func (s GitStatus) count(status string) int {
	n := 0
	for _, item := range s.FileStatus {
		if item.Status == status {
			n++
		}
	}
	return n
}
func (s GitStatus) UntrackedCount() int { return s.count("untracked") }
func (s GitStatus) ConflictCount() int  { return s.count("conflict") }

// GitBranches lists the local branch names and the checked-out branch if present.
type GitBranches struct {
	Branches      []string
	CurrentBranch *string
}

// Branches lists local branches and identifies the current branch.
func (g *Git) Branches(ctx context.Context, path string, options *GitOptions) (GitBranches, error) {
	result, err := g.run(ctx, path, pointerValue(options), "branch", "--format=%(refname:short)\t%(HEAD)")
	if err != nil {
		return GitBranches{}, err
	}
	branches := GitBranches{Branches: []string{}}
	for _, line := range strings.Split(strings.TrimSpace(result.Stdout), "\n") {
		name, head, _ := strings.Cut(strings.TrimSpace(line), "\t")
		if name == "" {
			continue
		}
		branches.Branches = append(branches.Branches, name)
		if head == "*" {
			branches.CurrentBranch = &name
		}
	}
	return branches, nil
}

// Status returns branch tracking and file status information.
func (g *Git) Status(ctx context.Context, path string, options *GitOptions) (GitStatus, error) {
	result, err := g.run(ctx, path, pointerValue(options), "status", "--porcelain=1", "-b")
	if err != nil {
		return GitStatus{}, err
	}
	status := GitStatus{FileStatus: []GitFileStatus{}}
	for _, raw := range strings.Split(result.Stdout, "\n") {
		line := strings.TrimRight(raw, "\t\r ")
		if strings.HasPrefix(line, "## ") {
			status.readBranch(line[3:])
			continue
		}
		if len(line) < 3 {
			continue
		}
		index, work, name := line[:1], line[1:2], line[3:]
		item := GitFileStatus{Name: name, IndexStatus: index, WorkingTreeStatus: work, Staged: index != " " && index != "?", Status: "unknown"}
		if index != "?" || work != "?" {
			if from, to, ok := strings.Cut(name, " -> "); ok {
				item.RenamedFrom = &from
				item.Name = to
			}
		}
		for _, kind := range []struct{ code, label string }{
			{"U", "conflict"}, {"R", "renamed"}, {"C", "copied"}, {"D", "deleted"}, {"A", "added"}, {"M", "modified"}, {"T", "typechange"}, {"?", "untracked"},
		} {
			if index == kind.code || work == kind.code {
				item.Status = kind.label
				break
			}
		}
		status.FileStatus = append(status.FileStatus, item)
	}
	return status, nil
}

func (s *GitStatus) readBranch(line string) {
	branch, tracking, _ := strings.Cut(line, " [")
	for _, part := range strings.Split(strings.TrimSuffix(tracking, "]"), ",") {
		label, count, _ := strings.Cut(strings.TrimSpace(part), " ")
		n, _ := strconv.Atoi(count)
		switch label {
		case "ahead":
			s.Ahead = n
		case "behind":
			s.Behind = n
		}
	}
	branch = strings.TrimPrefix(strings.TrimPrefix(branch, "No commits yet on "), "Initial commit on ")
	if strings.HasPrefix(branch, "HEAD") || strings.Contains(branch, "detached") {
		s.Detached = true
		return
	}
	name, upstream, _ := strings.Cut(branch, "...")
	s.CurrentBranch = gitOptionalText(name)
	s.Upstream = gitOptionalText(upstream)
}
