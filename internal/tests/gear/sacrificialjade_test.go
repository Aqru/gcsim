package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// A buff that is up at the start (stacks=1) is lost after 10s on field, also without a swap before.
func TestSacrificialJadeStartsOnField(t *testing.T) {
	em := map[int]float64{}
	play(t, []member{{name: "barbara", weapon: "sacrificialjade", params: "stacks=1"}}, "wait(720);", opts{seconds: 12, tick: func(c *core.Core) {
		em[c.F] = c.Player.ByIndex(0).Stat(attributes.EM)
	}})
	if em[590] != 40 || em[610] != 0 {
		t.Errorf("em from the weapon: %v before 10s and %v after, want 40 and 0", em[590], em[610])
	}
}
