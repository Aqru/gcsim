package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
)

// The dash discount after a normal attack belongs to the wielder, not to the ally who takes the field.
func TestWineAndSongDiscountIsPersonal(t *testing.T) {
	percent := map[int]float64{}
	play(t, []member{{name: "sucrose", weapon: "wineandsong", refine: 5}, {name: "yanfei", weapon: "apprenticesnotes"}},
		"sucrose attack:2, dash; yanfei dash;", opts{setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnDash, func(...any) {
				percent[c.Player.Active()] = c.Player.StamPercentMod(action.ActionDash)
			}, "test-dash")
		}})
	if got := percent[0]; got > -0.21 || got < -0.23 {
		t.Errorf("wielder: dash cost %+.2f, want -0.22", got)
	}
	if got, ok := percent[1]; !ok || got != 0 {
		t.Errorf("ally: dash cost %+.2f (dashed: %v), want 0", got, ok)
	}
}
