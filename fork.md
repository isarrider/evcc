# Differences of this fork

This is the fork `isarrider/evcc` of [evcc-io/evcc](https://github.com/evcc-io/evcc).
It exists to prepare pull requests for upstream. `master` is upstream `master` plus:

- two documentation changes: this file and the fork note at the top of `README.md`
- one fork-only feature: the log lines for current and duty cycle, see below
- a manual workflow that builds the Docker image of this fork, see below

None of these is meant to be sent upstream. Changes for upstream live on feature branches.

`master` is based on upstream release `0.322.0` (2026-12-31). Last updated 2027-01-01.

## Summary

| Change                               | Where                                   | What it changes                                                                   | Upstream PR                                                                                          | Breaking? | Risk                                   |
| ------------------------------------ | --------------------------------------- | --------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | --------- | -------------------------------------- |
| Fork documentation                   | `master`                                | `fork.md` and the fork note in `README.md`                                        | n/a, fork-only                                                                                       | 🟢 no     | 🟢 none                                |
| Responsive session stats             | `feature/responsive-session-info`       | loadpoint card shows as many session stats as fit                                 | [#37501](https://github.com/evcc-io/evcc/pull/37501)                                                 | 🟢 no     | 🟢 layout only, e2e specs pass locally |
| Log lines for current and duty cycle | `master`                                | debug log compares offered and measured current, and the duty cycle sent and used | duty cycle part: [#37516](https://github.com/evcc-io/evcc/pull/37516) 🔴 rejected, kept in this fork | 🟢 no     | 🟢 log lines only                      |
| Docker image of this fork            | `master`, `release/<version>-isarrider` | latest evcc release plus the patches of this fork                                 | n/a, fork-only                                                                                       | 🟢 no     | 🟡 updates only after a new build      |

None of the active changes is a breaking change: no API, MQTT, configuration, database or
template change, and no new setting.

## `feature/responsive-session-info`

The loadpoint card used to show one session stat (duration, solar, cost, CO2, ...) that had to be
switched through a dropdown. Now every available stat gets its own column, as many as the measured
width of the card allows.

- Narrow card: unchanged, one stat plus dropdown.
- Medium card: fixed columns for what fits, the rest stays in the dropdown behind a divider.
- Wide card: everything fits, the dropdown disappears.

How it works:

- `assets/js/components/Loadpoints/sessionInfoFit.ts` decides how many stats fit. If not all fit,
  it reserves the width of the widest stat the dropdown may show. Picking another stat therefore
  never changes the number of columns, at the cost of sometimes showing one column less than
  would strictly fit.
- `assets/js/components/Loadpoints/SessionInfo.vue` renders all stats. Stats that do not fit are
  laid out invisibly so their width is known. A `ResizeObserver` (window resize as fallback)
  refits when the card or the values change.
- Widths are measured independently of the scaling of unselected carousel cards, and the columns
  use digits of equal width, so columns do not come and go while the duration ticks.
- If no column fits, the dropdown uses the full cell width as tap area, as before.
- `assets/js/components/Loadpoints/Loadpoint.vue` gives the stats cell a larger share of the row
  from `sm` up.

Compatibility:

| Area                                                                      | Effect                                                                                                         | Rating                    |
| ------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- | ------------------------- |
| Backend, API, MQTT, config, database                                      | none                                                                                                           | 🟢                        |
| Remembered selection (local storage key per loadpoint)                    | same key and values, still honored                                                                             | 🟢                        |
| Visual layout                                                             | the "Charged" block sits slightly left of the exact row centre from `sm` up (row ratio 1:1:2 instead of 1:1:1) | 🟡                        |
| `data-testid` `sessionInfoSelect`, `sessionInfoLabel`, `sessionInfoValue` | now only exist on the dropdown cell, which is missing when everything fits                                     | 🟡 only for own e2e tests |
| Existing e2e specs (`basics`, `session-info-period`)                      | pinned to a 400px viewport to keep testing the dropdown                                                        | 🟡                        |

Verification (2026-12-26, commit `116142e`):

- Type check, lint, format and the unit test for the fit helper pass.
- Playwright was run with the UI of this branch on the released evcc 0.321.0 backend, because the
  Go build was not possible in the authoring environment. All session info specs pass.
- Full suite: 435 passed, 41 failed. 37 of the 41 fail in the same way with the unpatched UI. The
  other 4 passed 3 out of 3 times when repeated.
- No overflow and no console errors in the demo at 16 window widths (320 to 2560px) in English,
  German, French, Finnish and Dutch.
- Not covered: this branch together with a backend built from the same commit. Upstream CI does
  that.

## Log lines for current and duty cycle (fork-only)

Status: the duty cycle part was sent upstream as
[#37516](https://github.com/evcc-io/evcc/pull/37516) and 🔴 rejected by the maintainers in December 2026. It is kept in this fork together with the comparison of measured and offered current.

While charging, one debug line per cycle shows both gaps:

`charge current: 5.6A of 6A offered (-0.40A), duty cycle: 10.0% sent, 9.3% used (-0.7%)`

- offered: the current limit of the previous cycle, so the vehicle had time to follow it
- sent: the duty cycle the driver really wrote to the charger
- used: the duty cycle that belongs to the measured current, calculated per IEC 61851-1. It is not
  measured on the pilot line. A gap therefore does not tell whether the car or the wallbox causes it.
- chargers without duty cycle control only log the current part
- unit tests: `TestCurrentGap` and `TestDutyCycleGap`

### Duty cycle of the current limit

The debug log line for the charge current limit now also shows the control pilot PWM duty cycle
that was sent to the charger, for example `set charge current limit: 16A (duty cycle: 26.6%)`.

- Only for chargers that are controlled by duty cycle. The driver reports the value through the
  optional `api.DutyCycleGetter`, so it is exactly what was sent, including rounding.
- Implemented for the ABL drivers `abl` (eMH1, eMH2) and `abl-evcc`. All other chargers log the
  current only, as before.
- An earlier version calculated the value for every charger. That was wrong for DC chargers and for
  chargers that set the current in the vehicle.
- Not covered: the value is not read back or measured on the pilot line.
- Unit test: `TestDutyCycleLogSuffix`.

Background: a Hyundai Ioniq 6 on an ABL eMH1 constantly takes less current than requested. Measured
in 44 single phase charging sessions between July and December 2026:

| Requested | Duty cycle | Measured by the wallbox | Deviation     |
| --------- | ---------- | ----------------------- | ------------- |
| 6 A       | 10.0%      | 5.6 A                   | 0.40 A (6.7%) |
| 10.5 A    | 17.5%      | 9.97 A                  | 0.53 A (5.1%) |
| 16.3 A    | 27.1%      | 15.6 A                  | 0.66 A (4.1%) |
| 32 A      | 53.3%      | 30.9 A                  | 1.07 A (3.3%) |

The house meter shows about 1245 W at 6 A, evcc shows 1288 W because it multiplies the measured
current by a fixed 230 V. Whether the car or the wallbox causes the deviation is still open.

Verification (2026-12-27): the changed code and both ABL drivers were compiled and
tested with the real `api` package, with the rest of evcc stubbed. The logged value matches the
register value the eMH1 driver writes. A full build and `go test ./...` were not possible in the
authoring environment.

Compatibility: log output only, 🟢 not breaking.

## Docker image of this fork

`ghcr.io/isarrider/evcc` is the latest evcc release plus the responsive session stats and the log
lines for current and duty cycle. It is based on a release and not on `master`, so that switching
to the official image and back is possible at any time.

| Image tag           | Based on       | Platform |
| ------------------- | -------------- | -------- |
| `0.322.0-isarrider` | evcc `0.322.0` | arm64    |
| `0.321.1-isarrider` | evcc `0.321.1` | arm64    |
| `latest`            | newest build   | arm64    |

Build: **Actions → Fork Docker Image → Run workflow**, enter the evcc version. The workflow

1. takes the branch `release/<version>-isarrider`
2. runs all Go tests, nothing is built if one fails
3. builds the image and starts it once in demo mode, nothing is published if it does not get healthy
4. publishes it to `ghcr.io/isarrider/evcc`

evcc shows the version as `<version>+isarrider`. The `+` makes it equal to the release when evcc looks
for updates. With a `-` it would count as older and evcc would always offer the same release as an
update.

The version dialog shows `fork` as release and links the version to this section. The update check
still looks at the official evcc releases: a hint about a new version means that a new image can be
built, see below.

New evcc release:

1. create the branch `release/<version>-isarrider` from the upstream tag
2. add the patches as separate commits
3. run the workflow and update the table above

Do not push plain version tags like `0.321.1` to this fork, they start the upstream release workflow.

## Keeping the fork up to date

1. `master` is synced from upstream. Because of the fork-only changes this creates a merge
   commit instead of a fast-forward. If the top of `README.md` conflicts, keep the fork note.
2. New feature branches for upstream start from upstream `master`, not from this `master`.
   Otherwise the fork-only changes would end up in the upstream pull request.
3. Existing feature branches are updated by merging upstream `master` into them. Already pushed
   commits are never rewritten, fixes go on top as new commits.
4. When a branch is merged upstream, remove it from the table above.

This file was written by Claude.
