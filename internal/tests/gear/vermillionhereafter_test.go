package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// vermillionATK plays bennett and xiangling, drains both holders in turn after their bursts
// and returns the 4-piece ATK% of each at the given frames.
func vermillionATK(t *testing.T, script string, drains map[int]int, at map[int]int) map[int]float64 {
	t.Helper()
	got := map[int]float64{}
	play(t, []member{
		{name: "xiangling", weapon: "blacktassel", set: "vermillionhereafter", count: 4},
		{name: "bennett", weapon: "dullblade", set: "vermillionhereafter", count: 4},
	}, script, opts{seconds: 20, tick: func(c *core.Core) {
		if who, ok := drains[c.F]; ok {
			c.Player.Drain(info.DrainInfo{ActorIndex: who, Abil: "test drain", Amount: 10})
		}
		if who, ok := at[c.F]; ok {
			// without the 2-piece bonus
			got[c.F] = math.Round((c.Player.ByIndex(who).Stat(attributes.ATKP)-0.18)*100) / 100
		}
	}})
	return got
}

func TestVermillionCountsOwnHPLossOnly(t *testing.T) {
	got := vermillionATK(t, "wait(60); xiangling burst; wait(600);",
		map[int]int{200: 1, 300: 0}, map[int]int{190: 0, 250: 0, 350: 0})
	for f, want := range map[int]float64{190: 0.08, 250: 0.08, 350: 0.18} {
		if got[f] != want {
			t.Errorf("frame %v: ATK +%v, want +%v", f, got[f], want)
		}
	}
}

func TestVermillionTwoHolders(t *testing.T) {
	// the first holder stacks, leaves and loses everything; then the second one does the same
	got := vermillionATK(t, "wait(60); xiangling burst; wait(200); bennett attack; wait(60); bennett burst; wait(200); xiangling attack; wait(200);",
		map[int]int{200: 0, 620: 1}, map[int]int{250: 0, 480: 0, 640: 1, 1000: 1})
	for f, want := range map[int]float64{250: 0.18, 480: 0, 640: 0.18, 1000: 0} {
		if got[f] != want {
			t.Errorf("frame %v: ATK +%v, want +%v", f, got[f], want)
		}
	}
}
