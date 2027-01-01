#!/usr/bin/env bash
# Sends a sync-green event if every check on the open pull request from BRANCH passed, and stops at once if one still runs.
# Synced from the org's settings repo, whose Approve sync workflow then approves it, so edit it there.

# SETTINGS_REPO names that repo, and while it is empty the pull request waits for the owner.
set -euo pipefail

if [ -z "${SETTINGS_REPO:-}" ]; then
  echo "::warning::The SETTINGS_REPO secret is not set, so the owner approves this sync."
  exit 0
fi

pull=$(gh api "repos/$REPO/pulls?state=open&head=${REPO%%/*}:$BRANCH" --jq '.[] | "\(.number) \(.head.sha)"')
if [ -z "$pull" ]; then
  echo "No pull request is open from $BRANCH."
  exit 0
fi
read -r NUMBER SHA <<<"$pull"

# results prints each check run on SHA, then any commit status, as "completed CONCLUSION NAME" or "pending STATE NAME".
results() {
  gh api "repos/$REPO/commits/$SHA/check-runs?per_page=100" \
    --jq '.check_runs[] | "\(if .status == "completed" then "completed" else "pending" end) \(.conclusion) \(.name)"' || return
  gh api "repos/$REPO/commits/$SHA/status" \
    --jq 'select(.total_count > 0) | "\(if .state == "pending" then "pending" else "completed" end) \(.state) commit status"'
}

# The ruleset's suite registers a moment after the pull request event, so it is looked for by name.
# GitHub reports no check a ruleset workflow runs as required, so gh pr checks --required never lists it.
now=$(results)
if ! grep -qE '^[a-z]+ [a-z_]+ org-fitness / fitness$' <<<"$now" || grep -q '^pending ' <<<"$now"; then
  echo "A check still runs, and this job starts again when it ends."
  exit 0
fi
if grep -qvE '^completed (success|neutral|skipped) ' <<<"$now"; then
  echo "A check did not pass, so no sync-green event is sent."
  exit 0
fi
GH_TOKEN="$DISPATCH_TOKEN" gh api "repos/${REPO%%/*}/$SETTINGS_REPO/dispatches" \
  -f event_type=sync-green \
  -f "client_payload[repo]=${REPO#*/}" \
  -F "client_payload[number]=$NUMBER" \
  -f "client_payload[sha]=$SHA" >/dev/null
echo "Sent sync-green for ${REPO}#${NUMBER} at ${SHA:0:7}."
