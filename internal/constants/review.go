package constants

import "errors"

const (
	EVENT_REVIEW_OF      = "review-of"
	EVENT_REVIEW         = "review"
	VERDICT_PASS         = "pass"
	VERDICT_FAIL         = "fail"
	VERDICT_FLAG_HELP    = "pass or fail; required when the ticket is a review"
	REVIEW_FLAG_HELP     = "review a reported ticket: read-only, in its folder"
	REVIEW_BRIEF_FMT     = "Review the work of ticket %s (role %s). Do not change files. Look for bugs, security problems and missed requirements. Then run: acp report --verdict pass|fail --evidence \"your findings\"\n\nIts task:\n%s\n\nIts report:\n%s\n"
	REVIEW_EXTRA_FMT     = "\nAlso:\n%s\n"
	REVIEW_QUOTE_BYTES   = 8000
	REVIEW_NAME_PREFIX   = "review-"
	REVIEW_ERR_FLAGS     = "--review is read-only: not with --paths, --worktree, --receipt or --preview"
	EVENT_REWORK_NOTE    = "rework-note"
	REWORK_BRIEF_FMT     = "\n\nThis ticket was sent back: %s\n"
	RESUME_PROMPT_PREFIX = "This ticket was sent back and you have its earlier session. "
)

var (
	ERR_NEEDS_REVIEW = errors.New("this role needs a passing review before accept")
	ERR_VERDICT      = errors.New("a review is reported with --verdict pass or fail, and only a review takes a verdict")
)
