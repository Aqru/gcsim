package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// Itto's A1 speeds up the next slash only, not the normal attack that ends the slashes.
func TestIttoA1OnlySpeedsUpSlashes(t *testing.T) {
	normals, slashes := 0, 0
	play(t, []member{{name: "itto", weapon: "wastergreatsword"}}, "itto attack:4, charge:3, attack;", opts{
		seconds: 15,
		tick: func(c *core.Core) {
			if c.F != 1 {
				return
			}
			ch := c.Player.Chars()[0]
			reading := false
			// Amount runs whenever the action being set up reads the attack speed
			ch.AddStatMod(character.StatMod{
				Base:         modifier.NewBase("test-speed-probe", -1),
				AffectedStat: attributes.AtkSpd,
				Amount: func() []float64 {
					if reading {
						return nil
					}
					reading = true
					spd := ch.Stat(attributes.AtkSpd)
					reading = false
					prev, now := c.Player.CurrentState(), c.Player.StartingState()
					switch {
					case prev == action.ChargeAttackState && now == action.NormalAttackState:
						normals++
						if spd != 0 {
							t.Errorf("frame %v: attack speed of the normal attack after a slash is %v, want 0", c.F, spd)
						}
					case prev == action.ChargeAttackState && now == action.ChargeAttackState && spd > 0:
						slashes++
					}
					return nil
				},
			})
		},
	})
	if normals == 0 || slashes == 0 {
		t.Errorf("normal attacks after a slash %v, faster slashes %v: want both", normals, slashes)
	}
}

// Chongyun's A1 and Yun Jin's C6 raise only the normal attack speed.
func TestPartyNormalSpeedSkipsCharged(t *testing.T) {
	for _, tc := range []struct {
		buffer, weapon, use, key string
		want                     float64
	}{
		{"chongyun", "wastergreatsword", "skill", "chongyun-field", 0.08},
		{"yunjin", "beginnersprotector", "burst", "yunjin-c6", 0.12},
	} {
		t.Run(tc.buffer, func(t *testing.T) {
			seen := false
			play(t, []member{
				{name: "noelle", weapon: "wastergreatsword"},
				{name: tc.buffer, weapon: tc.weapon, cons: 6},
			}, tc.buffer+" "+tc.use+"; noelle attack:2;", opts{seconds: 8, tick: func(c *core.Core) {
				ch := c.Player.Chars()[0]
				if !ch.StatModIsActive(tc.key) || c.Player.Active() != 0 {
					return
				}
				speed := func(s action.AnimationState) float64 {
					c.Player.SetStartingState(s)
					defer c.Player.ClearStartingState()
					return ch.Stat(attributes.AtkSpd)
				}
				if speed(action.NormalAttackState) == tc.want {
					seen = true
				}
				if got := speed(action.ChargeAttackState); got != 0 {
					t.Fatalf("frame %v: charged attack speed %v, want 0", c.F, got)
				}
			}})
			if !seen {
				t.Error("no normal attack speed buff")
			}
		})
	}
}
