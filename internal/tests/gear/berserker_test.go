package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// The low HP bonus is a stat of the character: visible to stat reads and to reaction shares.
func TestBerserkerLowHPIsStat(t *testing.T) {
	at := func(ratio float64) (stat float64, shares []float64) {
		cr := stellarSwirlCR(t, stellarTeam("berserker", ""), stellarScript, func(c *core.Core) {
			char := c.Player.ByIndex(0)
			char.SetHPByRatio(ratio)
			stat = char.NonExtraStat(attributes.CR)
		})
		return stat, cr[0]
	}
	highStat, high := at(0.71)
	lowStat, low := at(0.69)
	if diff := lowStat - highStat; math.Abs(diff-0.24) > 1e-9 {
		t.Errorf("CRIT Rate stat +%.2f below 70%% HP, want +0.24", diff)
	}
	if len(low) == 0 || len(low) != len(high) {
		t.Fatalf("contributions: %v at low HP, %v at high", len(low), len(high))
	}
	for i := range low {
		if diff := low[i] - high[i]; math.Abs(diff-0.24) > 1e-9 {
			t.Errorf("Stellar Swirl share %v: CRIT Rate +%.2f, want +0.24", i, diff)
		}
	}
}
