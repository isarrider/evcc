package core

import (
	"testing"

	"github.com/evcc-io/evcc/api"
	"github.com/stretchr/testify/assert"
)

func TestCurrentGap(t *testing.T) {
	assert.Equal(t, "5.6A of 6A offered (-0.40A)", currentGap(5.6, 6))
	assert.Equal(t, "30.9A of 32A offered (-1.10A)", currentGap(30.9, 32))
	assert.Equal(t, "16A of 16A offered (+0.00A)", currentGap(16, 16))
	assert.Equal(t, "10.4A of 10A offered (+0.40A)", currentGap(10.4, 10))
}

type dutyCycleCharger struct {
	api.Charger
	dutyCycle float64
}

func (c *dutyCycleCharger) GetDutyCycle() float64 { return c.dutyCycle }

func TestDutyCycleLogSuffix(t *testing.T) {
	lp := &Loadpoint{charger: &dutyCycleCharger{dutyCycle: 26.6}}
	assert.Equal(t, " (duty cycle: 26.6%)", lp.dutyCycleLogSuffix())

	// charger is not controlled by duty cycle
	lp.charger = &featureCharger{}
	assert.Empty(t, lp.dutyCycleLogSuffix())
}

func TestDutyCycleGap(t *testing.T) {
	lp := &Loadpoint{charger: &dutyCycleCharger{dutyCycle: 10}}
	assert.Equal(t, ", duty cycle: 10.0% sent, 9.3% used (-0.7%)", lp.dutyCycleGap(5.6))

	lp.charger = &dutyCycleCharger{dutyCycle: 53.3}
	assert.Equal(t, ", duty cycle: 53.3% sent, 51.5% used (-1.8%)", lp.dutyCycleGap(30.9))

	// charger is not controlled by duty cycle
	lp.charger = &featureCharger{}
	assert.Empty(t, lp.dutyCycleGap(5.6))
}
