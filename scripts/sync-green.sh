#!/usr/bin/env bash
# Sends a sync-green event once every other check on sync pull request NUMBER passes at SHA.
# Synced from may-journal/.github, whose Approve sync workflow then approves it, so edit it there.
set -euo pipefail
shopt -s inherit_errexit

# results prints each other check run on SHA, then any commit status, as "completed CONCLUSION" or "pending STATE".
results() {
  gh api "repos/$REPO/commits/$SHA/check-runs?per_page=100" \
    --jq '.check_runs[] | select(.name != "sync-green" or .app.slug != "github-actions") | "\(if .status == "completed" then "completed" else "pending" end) \(.conclusion)"'
  gh api "repos/$REPO/commits/$SHA/status" \
    --jq 'select(.total_count > 0) | "\(if .state == "pending" then "pending" else "completed" end) \(.state)"'
}

# The required checks register a moment after the pull request event, so it first waits for them to appear.
until [ -n "$(gh pr checks "$NUMBER" --repo "$REPO" --required 2>/dev/null || true)" ]; do
  sleep 30
done
now=$(results)
while grep -q '^pending ' <<<"$now"; do
  sleep 30
  now=$(results)
done
if grep -qvE '^completed (success|neutral|skipped)$' <<<"$now"; then
  echo "A check did not pass, so no sync-green event is sent."
  exit 0
fi
GH_TOKEN="$DISPATCH_TOKEN" gh api repos/may-journal/.github/dispatches \
  -f event_type=sync-green \
  -f "client_payload[repo]=${REPO#*/}" \
  -F "client_payload[number]=$NUMBER" \
  -f "client_payload[sha]=$SHA" >/dev/null
echo "Sent sync-green for ${REPO}#${NUMBER} at ${SHA:0:7}."
