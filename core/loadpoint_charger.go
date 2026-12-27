package core

import (
	"fmt"

	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/core/keys"
)

// chargerHasFeature checks availability of charger feature
func (lp *Loadpoint) chargerHasFeature(f api.Feature) bool {
	return hasFeature(lp.charger, f)
}

// publishChargerFeature publishes availability of charger features
func (lp *Loadpoint) publishChargerFeature(f api.Feature) {
	lp.publish(keys.ChargerFeature+f.String(), lp.chargerHasFeature(f))
}

// dutyCycleLogSuffix returns the duty cycle for logging the current limit, empty if the charger does not use one
func (lp *Loadpoint) dutyCycleLogSuffix() string {
	c, ok := api.Cap[api.DutyCycleGetter](lp.charger)
	if !ok {
		return ""
	}

	return fmt.Sprintf(" (duty cycle: %.1f%%)", c.GetDutyCycle())
}

// dutyCycleGap compares the duty cycle sent to the charger with the one matching the measured current,
// empty if the charger does not use a duty cycle. The second value is calculated, not measured on the pilot line.
func (lp *Loadpoint) dutyCycleGap(measured float64) string {
	c, ok := api.Cap[api.DutyCycleGetter](lp.charger)
	if !ok {
		return ""
	}

	sent, used := c.GetDutyCycle(), currentToDutyCycle(measured)
	return fmt.Sprintf(", duty cycle: %.1f%% sent, %.1f%% used (%+.1f%%)", sent, used, used-sent)
}
