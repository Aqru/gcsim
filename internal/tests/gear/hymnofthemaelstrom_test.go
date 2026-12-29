package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Every stack has its own 10s, and the ATK buffs of two holders add up.
func TestHymnOfTheMaelstrom(t *testing.T) {
	heal := func(c *core.Core, char int) {
		c.Player.Heal(info.HealInfo{Caller: char, Target: 0, Message: "test", Type: info.HealTypeAbsolute, Src: 1})
	}
	// stacks of the first (R1) and of the second (R5) holder; both have enough HP for the ATK cap
	want := map[int][2]float64{99: {0, 0}, 650: {3, 0}, 720: {2, 0}, 820: {2, 1}, 1010: {1, 1}, 1250: {0, 1}, 1420: {0, 0}}
	var hpp, atkp float64
	play(t, []member{
		{name: "kokomi", weapon: "hymnofthemaelstrom", refine: 1, stats: "hp=60000"},
		{name: "barbara", weapon: "hymnofthemaelstrom", refine: 5, stats: "hp=60000"},
	}, "wait(1500);", opts{tick: func(c *core.Core) {
		k := c.Player.ByIndex(0)
		switch c.F {
		case 98:
			hpp, atkp = k.Stat(attributes.HPP), k.Stat(attributes.ATKP)
		case 100, 400, 640:
			heal(c, 0)
		case 810:
			heal(c, 1)
		}
		w, ok := want[c.F]
		if !ok {
			return
		}
		delete(want, c.F)
		if got := k.Stat(attributes.HPP) - hpp; math.Abs(got-0.04*w[0]) > 1e-9 {
			t.Errorf("frame %v: HP bonus %v, want %v", c.F, got, 0.04*w[0])
		}
		if got := k.Stat(attributes.ATKP) - atkp; math.Abs(got-0.08*w[0]-0.16*w[1]) > 1e-9 {
			t.Errorf("frame %v: ATK bonus %v, want %v", c.F, got, 0.08*w[0]+0.16*w[1])
		}
	}})
	if len(want) > 0 {
		t.Errorf("frames not reached: %v", want)
	}
}
