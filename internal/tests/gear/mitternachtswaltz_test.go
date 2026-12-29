package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Riptide Slash is Elemental Skill DMG and lands one frame after the normal attack that causes it. It has to refresh the
// normal attack buff like any other skill hit.
func TestMitternachtsWaltzRiptideSlash(t *testing.T) {
	slashes := 0
	play(t, []member{{name: "tartaglia", weapon: "mitternachtswaltz"}}, "tartaglia skill, attack:15;", opts{
		seconds: 15,
		setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				if args[1].(*info.AttackEvent).Info.Abil != "Riptide Slash" {
					return
				}
				slashes++
				// the weapon listens to the same event, so look at the buff after everyone has handled it
				f := c.F
				c.Tasks.Add(func() {
					char := c.Player.Chars()[0]
					if left := char.StatusExpiry("mitternachtswaltz-na") - f; left < 300 {
						t.Errorf("frame %v: the slash left the normal attack buff at %v frames, want 300", f, left)
					}
				}, 1)
			}, "test-slash")
		},
	})
	if slashes == 0 {
		t.Fatal("no Riptide Slash landed")
	}
}
