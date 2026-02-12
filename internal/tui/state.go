package tui

import (
	"strings"

	"github.com/iamkorun/gitclean/internal/config"
	gitpkg "github.com/iamkorun/gitclean/internal/git"
)

// AppState holds all TUI state shared across views.
type AppState struct {
	Branches     []gitpkg.Branch
	AllBranches  []gitpkg.Branch // unfiltered full list
	Cursor       int
	ScrollOffset int
	ViewHeight   int // visible rows in the branch list
	ActivePanel  string
	DryRun       bool
	Config       config.Config
	GitRunner    *gitpkg.Runner
	Message      string
	MessageIsOK  bool
	ShowHelp     bool
	ShowConfirm  bool
	SearchMode   bool
	SearchQuery  string

	// Branch mode: "merged" or "unmerged"
	BranchMode string
	BaseBranch string

	// File changes panel
	FileChanges      []gitpkg.FileChange
	FileScrollOffset int
	FileViewHeight   int
	fileChangeCache  map[string][]gitpkg.FileChange
	fileChangeBranch string // which branch is currently loaded

	// Stash mode
	Stashes                []gitpkg.Stash
	AllStashes             []gitpkg.Stash
	stashFileChangeCache   map[string][]gitpkg.FileChange
	stashFileChangeCurrent string

	// Mode cache — avoid re-running git on every mode switch
	cachedMerged   []gitpkg.Branch
	cachedUnmerged []gitpkg.Branch
	cachedStashes  []gitpkg.Stash
	mergedLoaded   bool
	unmergedLoaded bool
	stashesLoaded  bool

	// Render tracking — avoid redundant git calls
	lastRenderedCursor int
	fileChangesDirty   bool
}

// NewAppState creates initial state from loaded branches and config.
func NewAppState(branches []gitpkg.Branch, cfg config.Config, runner *gitpkg.Runner, baseBranch string) *AppState {
	return &AppState{
		Branches:             branches,
		AllBranches:          branches,
		Cursor:               0,
		ActivePanel:          viewBranchList,
		Config:               cfg,
		GitRunner:            runner,
		BranchMode:           "merged",
		BaseBranch:           baseBranch,
		fileChangeCache:      make(map[string][]gitpkg.FileChange),
		stashFileChangeCache: make(map[string][]gitpkg.FileChange),
		cachedMerged:         branches,
		mergedLoaded:         true,
		lastRenderedCursor:   -1,
		fileChangesDirty:     true,
	}
}

// IsStashMode returns true when the TUI is in stash management mode.
func (s *AppState) IsStashMode() bool {
	return s.BranchMode == "stash"
}

// ItemCount returns the number of items in the current list (branches or stashes).
func (s *AppState) ItemCount() int {
	if s.IsStashMode() {
		return len(s.Stashes)
	}
	return len(s.Branches)
}

// CurrentStash returns the stash at the cursor position.
func (s *AppState) CurrentStash() *gitpkg.Stash {
	if len(s.Stashes) == 0 {
		return nil
	}
	if s.Cursor < 0 || s.Cursor >= len(s.Stashes) {
		return nil
	}
	return &s.Stashes[s.Cursor]
}

// ToggleCurrentStash toggles the selection of the stash at cursor.
func (s *AppState) ToggleCurrentStash() {
	if st := s.CurrentStash(); st != nil {
		s.Stashes[s.Cursor].Selected = !s.Stashes[s.Cursor].Selected
	}
}

// SelectAllStashes selects all stashes.
func (s *AppState) SelectAllStashes() {
	for i := range s.Stashes {
		s.Stashes[i].Selected = true
	}
}

// DeselectAllStashes deselects all stashes.
func (s *AppState) DeselectAllStashes() {
	for i := range s.Stashes {
		s.Stashes[i].Selected = false
	}
}

// SelectedStashCount returns the number of stashes currently selected.
func (s *AppState) SelectedStashCount() int {
	count := 0
	for _, st := range s.Stashes {
		if st.Selected {
			count++
		}
	}
	return count
}

// SelectedStashes returns stashes that are currently selected.
func (s *AppState) SelectedStashes() []gitpkg.Stash {
	var selected []gitpkg.Stash
	for _, st := range s.Stashes {
		if st.Selected {
			selected = append(selected, st)
		}
	}
	return selected
}

// SelectedCount returns the number of branches currently selected.
func (s *AppState) SelectedCount() int {
	count := 0
	for _, b := range s.Branches {
		if b.Selected {
			count++
		}
	}
	return count
}

// SelectedBranches returns branches that are currently selected.
func (s *AppState) SelectedBranches() []gitpkg.Branch {
	var selected []gitpkg.Branch
	for _, b := range s.Branches {
		if b.Selected {
			selected = append(selected, b)
		}
	}
	return selected
}

// CurrentBranch returns the branch at the cursor position.
func (s *AppState) CurrentBranch() *gitpkg.Branch {
	if len(s.Branches) == 0 {
		return nil
	}
	if s.Cursor < 0 || s.Cursor >= len(s.Branches) {
		return nil
	}
	return &s.Branches[s.Cursor]
}

// ToggleCurrent toggles the selection of the branch at cursor.
func (s *AppState) ToggleCurrent() {
	if b := s.CurrentBranch(); b != nil {
		s.Branches[s.Cursor].Selected = !s.Branches[s.Cursor].Selected
	}
}

// SelectAll selects all branches.
func (s *AppState) SelectAll() {
	for i := range s.Branches {
		s.Branches[i].Selected = true
	}
}

// DeselectAll deselects all branches.
func (s *AppState) DeselectAll() {
	for i := range s.Branches {
		s.Branches[i].Selected = false
	}
}

// MarkFileChangesDirty flags that file changes need reloading on next render.
func (s *AppState) MarkFileChangesDirty() {
	s.fileChangesDirty = true
}

// NeedsFileChangeLoad returns true if cursor moved since last load.
func (s *AppState) NeedsFileChangeLoad() bool {
	if s.fileChangesDirty || s.Cursor != s.lastRenderedCursor {
		s.lastRenderedCursor = s.Cursor
		s.fileChangesDirty = false
		return true
	}
	return false
}

// MoveUp moves the cursor up and adjusts scroll.
func (s *AppState) MoveUp() {
	if s.Cursor > 0 {
		s.Cursor--
		s.fixScroll()
	}
}

// MoveDown moves the cursor down and adjusts scroll.
func (s *AppState) MoveDown() {
	if s.Cursor < s.ItemCount()-1 {
		s.Cursor++
		s.fixScroll()
	}
}

// PageUp moves the cursor up by one page.
func (s *AppState) PageUp() {
	page := s.ViewHeight
	if page < 1 {
		page = 1
	}
	s.Cursor -= page
	if s.Cursor < 0 {
		s.Cursor = 0
	}
	s.fixScroll()
}

// PageDown moves the cursor down by one page.
func (s *AppState) PageDown() {
	page := s.ViewHeight
	if page < 1 {
		page = 1
	}
	s.Cursor += page
	if s.Cursor >= s.ItemCount() {
		s.Cursor = s.ItemCount() - 1
	}
	if s.Cursor < 0 {
		s.Cursor = 0
	}
	s.fixScroll()
}

// MoveToTop moves the cursor to the first item.
func (s *AppState) MoveToTop() {
	s.Cursor = 0
	s.fixScroll()
}

// MoveToBottom moves the cursor to the last item.
func (s *AppState) MoveToBottom() {
	s.Cursor = s.ItemCount() - 1
	if s.Cursor < 0 {
		s.Cursor = 0
	}
	s.fixScroll()
}

// fixScroll keeps cursor within the visible viewport.
func (s *AppState) fixScroll() {
	if s.ViewHeight <= 0 {
		return
	}
	// Cursor above viewport — scroll up
	if s.Cursor < s.ScrollOffset {
		s.ScrollOffset = s.Cursor
	}
	// Cursor below viewport — scroll down
	if s.Cursor >= s.ScrollOffset+s.ViewHeight {
		s.ScrollOffset = s.Cursor - s.ViewHeight + 1
	}
}

// ApplyFilter filters branches (or stashes) by the current SearchQuery.
// Selection state is preserved via AllBranches/AllStashes.
func (s *AppState) ApplyFilter() {
	query := strings.ToLower(s.SearchQuery)

	if s.IsStashMode() {
		if query == "" {
			s.Stashes = s.AllStashes
		} else {
			var filtered []gitpkg.Stash
			for _, st := range s.AllStashes {
				text := strings.ToLower(st.Message + " " + st.Branch + " " + st.Ref)
				if strings.Contains(text, query) {
					filtered = append(filtered, st)
				}
			}
			s.Stashes = filtered
		}
		s.Cursor = 0
		s.ScrollOffset = 0
		return
	}

	if query == "" {
		s.Branches = s.AllBranches
	} else {
		var filtered []gitpkg.Branch
		for _, b := range s.AllBranches {
			name := b.Name
			if b.IsRemote {
				name = b.Remote + "/" + name
			}
			if strings.Contains(strings.ToLower(name), query) {
				filtered = append(filtered, b)
			}
		}
		s.Branches = filtered
	}
	s.Cursor = 0
	s.ScrollOffset = 0
}

// HasActiveFilter returns true when a search filter is applied (not in search mode).
func (s *AppState) HasActiveFilter() bool {
	return !s.SearchMode && s.SearchQuery != ""
}

// ClearFilter restores the full list (branches or stashes).
func (s *AppState) ClearFilter() {
	s.SearchQuery = ""
	if s.IsStashMode() {
		s.Stashes = s.AllStashes
	} else {
		s.Branches = s.AllBranches
	}
	s.Cursor = 0
	s.ScrollOffset = 0
}

// LoadFileChanges lazily loads (with caching) the file diff for the current item.
func (s *AppState) LoadFileChanges() {
	if s.IsStashMode() {
		s.loadStashFileChanges()
		return
	}

	b := s.CurrentBranch()
	if b == nil {
		s.FileChanges = nil
		s.fileChangeBranch = ""
		return
	}

	key := b.Name
	if b.IsRemote {
		key = b.Remote + "/" + b.Name
	}

	if key == s.fileChangeBranch {
		return // already loaded
	}

	if cached, ok := s.fileChangeCache[key]; ok {
		s.FileChanges = cached
		s.fileChangeBranch = key
		s.FileScrollOffset = 0
		return
	}

	ref := b.Name
	if b.IsRemote {
		ref = b.Remote + "/" + b.Name
	}

	changes, err := s.GitRunner.DiffFileStats(s.BaseBranch, ref)
	if err != nil {
		s.FileChanges = nil
	} else {
		s.FileChanges = changes
		s.fileChangeCache[key] = changes
	}
	s.fileChangeBranch = key
	s.FileScrollOffset = 0
}

func (s *AppState) loadStashFileChanges() {
	st := s.CurrentStash()
	if st == nil {
		s.FileChanges = nil
		s.stashFileChangeCurrent = ""
		return
	}

	key := st.Ref
	if key == s.stashFileChangeCurrent {
		return
	}

	if cached, ok := s.stashFileChangeCache[key]; ok {
		s.FileChanges = cached
		s.stashFileChangeCurrent = key
		s.FileScrollOffset = 0
		return
	}

	changes, err := s.GitRunner.StashShow(st.Ref)
	if err != nil {
		s.FileChanges = nil
	} else {
		s.FileChanges = changes
		s.stashFileChangeCache[key] = changes
	}
	s.stashFileChangeCurrent = key
	s.FileScrollOffset = 0
}

// InvalidateFileChangeCache clears the file change cache (e.g. on mode toggle).
func (s *AppState) InvalidateFileChangeCache() {
	s.fileChangeCache = make(map[string][]gitpkg.FileChange)
	s.stashFileChangeCache = make(map[string][]gitpkg.FileChange)
	s.FileChanges = nil
	s.fileChangeBranch = ""
	s.stashFileChangeCurrent = ""
	s.FileScrollOffset = 0
	s.fileChangesDirty = true
	s.lastRenderedCursor = -1
}

// FileScrollUp scrolls the file changes panel up.
func (s *AppState) FileScrollUp() {
	if s.FileScrollOffset > 0 {
		s.FileScrollOffset--
	}
}

// FileScrollDown scrolls the file changes panel down.
func (s *AppState) FileScrollDown() {
	maxOffset := len(s.FileChanges) - s.FileViewHeight + 2 // +2 for summary line + blank
	if maxOffset < 0 {
		maxOffset = 0
	}
	if s.FileScrollOffset < maxOffset {
		s.FileScrollOffset++
	}
}

// SwitchMode changes the TUI mode ("merged", "unmerged", "stash").
// Uses cached data when available; only calls git on first load.
// Returns an error message string (empty on success).
func (s *AppState) SwitchMode(target string) string {
	if target == s.BranchMode {
		return ""
	}

	// Save current list back to cache before switching
	switch s.BranchMode {
	case "merged":
		s.cachedMerged = s.AllBranches
	case "unmerged":
		s.cachedUnmerged = s.AllBranches
	case "stash":
		s.cachedStashes = s.AllStashes
	}

	s.BranchMode = target
	s.Cursor = 0
	s.ScrollOffset = 0
	s.SearchMode = false
	s.SearchQuery = ""
	s.fileChangesDirty = true
	s.lastRenderedCursor = -1

	switch target {
	case "merged":
		if !s.mergedLoaded {
			branches, err := s.loadBranchList(true)
			if err != nil {
				s.BranchMode = "merged" // stay but show error
				return err.Error()
			}
			s.cachedMerged = branches
			s.mergedLoaded = true
		}
		s.Branches = s.cachedMerged
		s.AllBranches = s.cachedMerged
		s.Stashes = nil
		s.AllStashes = nil

	case "unmerged":
		if !s.unmergedLoaded {
			branches, err := s.loadBranchList(false)
			if err != nil {
				return err.Error()
			}
			s.cachedUnmerged = branches
			s.unmergedLoaded = true
		}
		s.Branches = s.cachedUnmerged
		s.AllBranches = s.cachedUnmerged
		s.Stashes = nil
		s.AllStashes = nil

	case "stash":
		if !s.stashesLoaded {
			stashes, err := s.GitRunner.ListStashes()
			if err != nil {
				return err.Error()
			}
			s.cachedStashes = stashes
			s.stashesLoaded = true
		}
		s.Stashes = s.cachedStashes
		s.AllStashes = s.cachedStashes
	}

	return ""
}

// loadBranchList fetches merged or unmerged branches with remote/age filtering.
func (s *AppState) loadBranchList(merged bool) ([]gitpkg.Branch, error) {
	var branches []gitpkg.Branch
	var err error
	if merged {
		branches, err = s.GitRunner.ListMergedBranches(s.BaseBranch, s.Config.Protected)
	} else {
		branches, err = s.GitRunner.ListUnmergedBranches(s.BaseBranch, s.Config.Protected)
	}
	if err != nil {
		return nil, err
	}

	if s.Config.Settings.IncludeRemote {
		var remote []gitpkg.Branch
		if merged {
			remote, _ = s.GitRunner.ListRemoteMergedBranches(s.BaseBranch, s.Config.Protected)
		} else {
			remote, _ = s.GitRunner.ListRemoteUnmergedBranches(s.BaseBranch, s.Config.Protected)
		}
		branches = append(branches, remote...)
	}

	if s.Config.Settings.MinAgeDays > 0 {
		var filtered []gitpkg.Branch
		for _, b := range branches {
			if b.DaysSinceMerge() >= s.Config.Settings.MinAgeDays {
				filtered = append(filtered, b)
			}
		}
		branches = filtered
	}

	return branches, nil
}

// InvalidateModeCache clears cached branch/stash data (e.g. after delete/drop).
func (s *AppState) InvalidateModeCache() {
	s.mergedLoaded = false
	s.unmergedLoaded = false
	s.stashesLoaded = false
	s.cachedMerged = nil
	s.cachedUnmerged = nil
	s.cachedStashes = nil
}

// SyncSelectionToAll propagates selection changes from Branches back to AllBranches.
func (s *AppState) SyncSelectionToAll() {
	selected := make(map[string]bool)
	for _, b := range s.Branches {
		key := b.Name
		if b.IsRemote {
			key = b.Remote + "/" + key
		}
		selected[key] = b.Selected
	}
	for i := range s.AllBranches {
		key := s.AllBranches[i].Name
		if s.AllBranches[i].IsRemote {
			key = s.AllBranches[i].Remote + "/" + key
		}
		if val, ok := selected[key]; ok {
			s.AllBranches[i].Selected = val
		}
	}
}
