#!/bin/sh
set -eu

version=${1#v}
dist=$2
tap=krafterlabs/homebrew-tap
tag=acp-v$version
branch=acp-$version

if [ -z "${GH_TOKEN:-}" ]; then
	echo "::notice::HOMEBREW_TAP_TOKEN is not set; the Homebrew tap was not updated."
	exit 0
fi

if ! gh release view "$tag" --repo "$tap" >/dev/null 2>&1; then
	gh release create "$tag" --repo "$tap" --title "acp $version" --notes "acp $version binaries."
fi
gh release upload "$tag" --repo "$tap" --clobber "$dist"/acp_*.tar.gz "$dist/checksums.txt"

dir=${TAP_DIR:-$(mktemp -d)}
gh repo clone "$tap" "$dir" -- -q
cd "$dir"
sed "s#/krafterlabs/agent-control-plane/releases/download/v#/$tap/releases/download/acp-v#" Formula/acp.rb >Formula/acp.rb.new
mv Formula/acp.rb.new Formula/acp.rb
bash scripts/bump.sh Formula/acp.rb "$version"
git checkout -q -b "$branch"
git -c user.name="github-actions[bot]" -c user.email="41898282+github-actions[bot]@users.noreply.github.com" commit -q -am "acp $version"
git -c credential.helper= -c credential.helper='!gh auth git-credential' push -q --force origin "$branch"
if [ -z "$(gh pr list --repo "$tap" --head "$branch" --json number --jq '.[].number')" ]; then
	gh pr create --repo "$tap" --head "$branch" --title "acp $version" --body "Point the acp formula at $version. Opened by the release workflow."
fi
