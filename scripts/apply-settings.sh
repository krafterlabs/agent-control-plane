#!/bin/sh
set -eu

case "${1:-}" in
--yes) apply=1 ;;
"") apply=0 ;;
*)
	echo "usage: apply-settings.sh [--yes]" >&2
	exit 2
	;;
esac

command -v gh >/dev/null 2>&1 || { echo "apply-settings: gh CLI is required" >&2; exit 1; }
repo=$(gh repo view --json nameWithOwner --jq .nameWithOwner)

echo "repository: $repo"
echo "merging:    squash only, delete head branch after merge"
echo "actions:    enabled for all actions, default workflow token read-only, Actions may not approve pull requests"
echo "security:   vulnerability alerts, Dependabot security updates, secret scanning and push protection on"

if [ "$apply" -ne 1 ]; then
	echo "dry run: pass --yes to apply"
	exit 0
fi

gh api -X PATCH "repos/$repo" \
	-F allow_squash_merge=true -F allow_merge_commit=false -F allow_rebase_merge=false \
	-F delete_branch_on_merge=true -f squash_merge_commit_title=PR_TITLE -f squash_merge_commit_message=PR_BODY >/dev/null
gh api -X PUT "repos/$repo/actions/permissions" -F enabled=true -f allowed_actions=all -F sha_pinning_required=true >/dev/null
gh api -X PUT "repos/$repo/actions/permissions/workflow" -f default_workflow_permissions=read -F can_approve_pull_request_reviews=false >/dev/null
gh api -X PUT "repos/$repo/vulnerability-alerts" >/dev/null
gh api -X PUT "repos/$repo/automated-security-fixes" >/dev/null
gh api -X PATCH "repos/$repo" -f 'security_and_analysis[secret_scanning][status]=enabled' \
	-f 'security_and_analysis[secret_scanning_push_protection][status]=enabled' >/dev/null
echo "applied"
