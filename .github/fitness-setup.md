# Fitness setup

<!-- cspell:words fitnessrc -->

The org's settings repo holds the source copy; org-settings syncs it by PR.

## Local hooks

Follow Fitness's [latest installer setup](https://github.com/may-journal/fitness-runner/blob/main/docs/ci.md#install-latest). It installs to `$HOME/.local/share/fitness` unless `FITNESS_INSTALL_DIR` names another folder, and the synced hooks follow the same rule.

The synced hooks run `${FITNESS_INSTALL_DIR:-$HOME/.local/share/fitness}/fitness-install` at the version `engineVersion` in `.fitnessrc.json` names, else the latest. Before switching, review existing hooks and retain custom checks using the [shared hook guidance](https://github.com/may-journal/fitness-runner/blob/main/docs/adoption.md#per-repo-pieces). Keep custom message and push checks until their migration is reviewed; the sync leaves their files intact.

At each checkout's root, activate the synced hook directory and run Fitness:

```sh
git config --local core.hooksPath .fitness-hooks
"${FITNESS_INSTALL_DIR:-$HOME/.local/share/fitness}/fitness-install" --version latest
```

## Engine pin

Set `engineVersion` in `.fitnessrc.json` to hold the synced hooks on an exact release such as `v1.95.2`, or on a major such as `v1`. A major pin needs an installer from v1.95.1 on. A value that names no release refuses the commit. The setup command above still runs the latest engine.

## Check pins

Each Fitness check installs on its own, and the synced hooks set `FITNESS_WITH_CHECKS=pinned`, so they install only the checks `checkVersions` in `.fitnessrc.json` pins. The sync writes `checkVersions` into each repo that sets none. It pins the checks an external policy lists, else `{"*": "v2"}` for every check.

When a repo's only pin is `"*"` on an older major, the sync moves it to the default. An exact release, a newer major and a config with any other pin stay as they are. See [check versions](https://github.com/may-journal/fitness-runner/blob/main/docs/check-protocol.md#check-versions).

## Agent accounts

`agentAccounts` in `.fitnessrc.json` lists the logins agents write as. Fitness lets a listed account comment on a pull request only to answer a person. The sync writes our list into each repo that sets none, and an empty list turns the rule off.

## Dependabot

The synced Org pipeline caller completes each Dependabot pull request, so PR check passes it unchanged. It needs the automation App's `AUTOMATION_APP_ID` and `AUTOMATION_APP_KEY` as Actions secrets and as Dependabot secrets, since Dependabot's runs read only Dependabot secrets. Set both at the org level, once.

## Workflow ownership

The required Fitness suite runs at the org level. The sync distributes one repo-level caller, `.github/workflows/org-pipeline.yml`, which hands every other event to fitness-runner's router. It also distributes the check pins, local hooks, and this setup note through reviewable PRs. Installation and hook activation remain local setup steps.

For common behavior, see Fitness's [CI guide](https://github.com/may-journal/fitness-runner/blob/main/docs/ci.md) and [cache and version policy](https://github.com/may-journal/fitness-runner/blob/main/docs/ci.md#cache-and-versions).
