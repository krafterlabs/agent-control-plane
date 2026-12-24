package constants

const (
	WORKTREE_DIR           = "worktrees"
	WORKTREE_BRANCH_PREFIX = "acp/"
	WORKTREE_ID_BYTES      = 3
	WORKTREE_FLAG_HELP     = "give the ticket its own git worktree and branch"
	WORKTREE_BRIEF_FMT     = "\n\nYou are in your own git worktree on branch %s. Commit your work on this branch before you report."
	WORKTREE_NOTE_FMT      = "worktree %s on branch %s\n"
	WORKTREE_DIRTY_NOTE    = "note: uncommitted changes in the repository are not in the worktree"
	WORKTREE_ERR_REPO_FMT  = "--worktree needs a git repository with a commit: %s"
	WORKTREE_ERR_ABS_PATHS = "--worktree needs relative --paths; an absolute path would point outside the worktree"
	WORKTREE_ERR_RECEIPT   = "--worktree and --receipt are exclusive"
)
