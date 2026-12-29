package gear

import (
	"math"
	"slices"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// EM of the bow itself at level 90
const cloudforgedBase = 165.384

// Any loss of energy gives a stack, the cost of a burst too: R1 is 40 EM for 18s, up to 2 stacks.
func TestCloudforgedBurstCost(t *testing.T) {
	em := map[int]float64{}
	// the wait drops the buff of the first burst
	play(t, []member{{name: "yelan", weapon: "cloudforged", stats: "er=1"}}, "yelan burst; wait(1200); yelan burst;", opts{
		seconds: 35,
		tick:    func(c *core.Core) { em[c.F] = math.Round(c.Player.ByIndex(0).Stat(attributes.EM) - cloudforgedBase) },
	})
	var seen []float64
	for f := 1; f < len(em); f++ {
		if em[f] != em[f-1] {
			seen = append(seen, em[f])
		}
	}
	want := []float64{40, 0, 40}
	if !slices.Equal(seen, want) {
		t.Errorf("EM steps: %v, want %v", seen, want)
	}
}

func TestCloudforgedStacks(t *testing.T) {
	var em []float64
	play(t, []member{{name: "yelan", weapon: "cloudforged"}}, "wait(60);", opts{
		seconds: 25,
		tick: func(c *core.Core) {
			char := c.Player.ByIndex(0)
			switch c.F {
			case 10, 20, 30:
				char.Energy = 60
				char.ConsumeEnergyPartial(0, 20)
			case 40: // nothing to lose
				char.Energy = 0
				char.AddEnergy("test", -5)
			}
			if c.F%10 == 5 {
				em = append(em, math.Round(char.Stat(attributes.EM)-cloudforgedBase))
			}
		},
	})
	for i, want := range []float64{0, 40, 80, 80, 80} {
		if em[i] != want {
			t.Errorf("EM at frame %v: %v, want %v", i*10+5, em[i], want)
		}
	}
	// 18s after the third loss
	if at := (30 + 18*60) / 10; em[at-1] != 80 || em[at+1] != 0 {
		t.Errorf("EM around the end: %v", em[at-2:at+2])
	}
}
