# Differences of this fork

This is the fork `isarrider/evcc` of [evcc-io/evcc](https://github.com/evcc-io/evcc).
It exists to prepare pull requests for upstream. `master` is upstream `master` plus two
documentation changes: this file and the fork note at the top of `README.md`. Neither is meant
to be sent upstream. All code changes live on feature branches.

`master` is based on upstream commit `f9c6c32` (2026-12-25). Last updated 2026-12-26.

## Summary

| Branch                            | What it changes                                                | Upstream PR                                          | Breaking? | Risk                                   |
| --------------------------------- | -------------------------------------------------------------- | ---------------------------------------------------- | --------- | -------------------------------------- |
| `master`                          | documentation only: `fork.md` and the fork note in `README.md` | n/a, fork-only                                       | 🟢 no     | 🟢 none                                |
| `feature/responsive-session-info` | loadpoint card shows as many session stats as fit              | [#37501](https://github.com/evcc-io/evcc/pull/37501) | 🟢 no     | 🟢 layout only, e2e specs pass locally |
| `feature/log-duty-cycle`          | debug log shows the control pilot duty cycle                   | not opened yet                                       | 🟢 no     | 🟡 log line only, but not compiled yet |
| `Responsive_Charging_Info`        | first browser-edited attempt at the responsive stats           | none                                                 | 🔴 broken | 🔴 obsolete                            |
| `Print-duty-cycle`                | first version of the duty cycle log                            | none                                                 | 🟢 no     | 🟡 obsolete, based on an old master    |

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

## `feature/log-duty-cycle`

The debug log line for the charge current limit now also shows the control pilot PWM duty cycle,
for example `set charge current limit: 16A (duty cycle: 26.7%)`.

- `currentToDutyCycle` converts per IEC 61851-1: 6 to 51 A is current / 0.6, 51 to 80 A is
  current / 2.5 + 64, above 80 A gives 96.
- The value is omitted for heating and integrated devices (no control pilot) and below 6 A (no
  duty cycle defined).
- Unit test: `TestCurrentToDutyCycle`.

Verification: only formatting, syntax and the conversion formula (as a standalone copy) were
checked. The Go code was not compiled and `go test ./core` was not run yet.

Compatibility: log output only, 🟢 not breaking. Known quirk: between 51 and 52.5 A the second
formula gives about 84.4 to 85 percent, slightly below the 85 percent at 51 A.

## Old branches

| Branch                     | Status                                                                                                                                                                                                                                                            |
| -------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Responsive_Charging_Info` | 🔴 Broken. The last commit overwrote `Loadpoints.vue` with the contents of `Loadpoint.vue`, the real `Loadpoint.vue` was never updated. Based on the session info component from before the November 2026 rewrite. Replaced by `feature/responsive-session-info`. |
| `Print-duty-cycle`         | 🟡 Replaced by `feature/log-duty-cycle`, which is the same change on top of current master, limited to devices with a control pilot.                                                                                                                              |

Both are left untouched on purpose, pushed commits are never replaced. They can be deleted once the
new branches are merged upstream.

## Keeping the fork up to date

1. `master` is synced from upstream. Because of the two documentation changes this creates a merge
   commit instead of a fast-forward. If the top of `README.md` conflicts, keep the fork note.
2. New feature branches for upstream start from upstream `master`, not from this `master`.
   Otherwise the documentation changes would end up in the upstream pull request.
3. Existing feature branches are updated by merging upstream `master` into them. Already pushed
   commits are never rewritten, fixes go on top as new commits.
4. When a branch is merged upstream, remove it from the table above.

This file was written by Claude.
