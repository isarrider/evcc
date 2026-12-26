# Differences of this fork

This is the fork `isarrider/evcc` of [evcc-io/evcc](https://github.com/evcc-io/evcc).
It exists to prepare pull requests for upstream. `master` is kept identical to upstream
`master`, all changes live on feature branches. This file is the only fork-specific file
and is not meant to be sent upstream.

Last checked against upstream commit `f9c6c32` (2026-12-25).

## Summary

| Branch | What it changes | Upstream PR | Breaking? | Risk |
| ------ | --------------- | ----------- | --------- | ---- |
| `master` | nothing, mirrors upstream | n/a | 🟢 no | 🟢 none |
| `feature/responsive-session-info` | loadpoint card shows as many session stats as fit | [#37501](https://github.com/evcc-io/evcc/pull/37501) | 🟢 no | 🟡 layout, e2e specs not run by the author |
| `feature/log-duty-cycle` | debug log shows the control pilot duty cycle | not opened yet | 🟢 no | 🟢 log line only |
| `Responsive_Charging_Info` | first browser-edited attempt at the responsive stats | none | 🔴 broken | 🔴 obsolete |
| `Print-duty-cycle` | first version of the duty cycle log | none | 🟢 no | 🟡 obsolete, based on an old master |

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
  it reserves the width of the widest stat the dropdown may show.
- `assets/js/components/Loadpoints/SessionInfo.vue` renders all stats. Stats that do not fit are
  laid out invisibly so their width is known. A `ResizeObserver` (window resize as fallback)
  refits when the card or the values change.
- `assets/js/components/Loadpoints/Loadpoint.vue` gives the stats cell a larger share of the row
  from `sm` up.

Compatibility:

| Area | Effect | Rating |
| ---- | ------ | ------ |
| Backend, API, MQTT, config, database | none | 🟢 |
| Remembered selection (local storage key per loadpoint) | same key and values, still honored | 🟢 |
| Visual layout | the "Charged" block sits slightly left of the exact row centre from `sm` up (row ratio 1:1:2 instead of 1:1:1) | 🟡 |
| `data-testid` `sessionInfoSelect`, `sessionInfoLabel`, `sessionInfoValue` | now only exist on the dropdown cell, which is missing when everything fits | 🟡 only for own e2e tests |
| Existing e2e specs (`basics`, `session-info-period`) | pinned to a 400px viewport to keep testing the dropdown | 🟡 |

Verification so far: type check, lint, format and the unit test for the fit helper pass. The real
`Loadpoint` component was rendered in Chrome at 360 to 1300px. The Playwright specs and the Go
build could not be run by the author, CI has to confirm them.

## `feature/log-duty-cycle`

The debug log line for the charge current limit now also shows the control pilot PWM duty cycle,
for example `set charge current limit: 16A (duty cycle: 26.7%)`.

- `currentToDutyCycle` converts per IEC 61851-1: 6 to 51 A is current / 0.6, 51 to 80 A is
  current / 2.5 + 64, above 80 A gives 96.
- The value is omitted for heating and integrated devices (no control pilot) and below 6 A (no
  duty cycle defined).
- Unit test: `TestCurrentToDutyCycle`.

Compatibility: log output only, 🟢 not breaking. Known quirk: between 51 and 52.5 A the second
formula gives about 84.4 to 85 percent, slightly below the 85 percent at 51 A.

## Old branches

| Branch | Status |
| ------ | ------ |
| `Responsive_Charging_Info` | 🔴 Broken. The last commit overwrote `Loadpoints.vue` with the contents of `Loadpoint.vue`, the real `Loadpoint.vue` was never updated. Based on the session info component from before the November 2026 rewrite. Replaced by `feature/responsive-session-info`. |
| `Print-duty-cycle` | 🟡 Replaced by `feature/log-duty-cycle`, which is the same change rebased onto current master. |

Both are left untouched on purpose, pushed commits are never replaced. They can be deleted once the
new branches are merged upstream.

## Keeping the fork up to date

1. `master` is synced from upstream, never committed to directly.
2. Feature branches are rebased or merged onto the new `master` before a pull request is updated.
   Already pushed commits are not rewritten, fixes go on top as new commits.
3. When a branch is merged upstream, remove it from the table above.

This file was written by Claude.
