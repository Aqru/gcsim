package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// sacrificialReadyHit lands Elemental Skill hits while the skill is ready, then uses the skill and keeps
// hitting: the proc must be spent by the first hits, so the skill stays on cooldown.
func sacrificialReadyHit(t *testing.T, holder, weapon string) {
	t.Helper()
	const icd = "sacrificial-cd"
	spent, used, wasOnCD, resets := false, false, false, 0
	play(t, []member{{name: holder, weapon: weapon, refine: 5}}, "wait(120); "+holder+" skill; wait(300);", opts{
		seconds: 8,
		tick: func(c *core.Core) {
			char := c.Player.Chars()[0]
			onCD := char.Cooldown(action.ActionSkill) > 0
			used = used || onCD
			if !used && char.StatusIsActive(icd) {
				spent = true
			}
			if wasOnCD && !onCD {
				resets++
			}
			wasOnCD = onCD
			if c.F%10 != 0 {
				return
			}
			ai := info.AttackInfo{
				ActorIndex: 0,
				Abil:       "test skill hit",
				AttackTag:  attacks.AttackTagElementalArt,
				ICDTag:     attacks.ICDTagNone,
				ICDGroup:   attacks.ICDGroupDefault,
				StrikeType: attacks.StrikeTypeDefault,
				Element:    attributes.Physical,
				Mult:       1,
			}
			c.QueueAttack(ai, combat.NewSingleTargetHit(c.Combat.PrimaryTarget().Key()), 0, 0)
		},
	})
	if !spent {
		t.Errorf("%v: hits with the skill ready did not spend the proc", weapon)
	}
	if resets != 0 {
		t.Errorf("%v: skill cooldown was reset %v times, want 0: the proc is on its own cooldown", weapon, resets)
	}
}
