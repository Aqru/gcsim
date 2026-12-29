package gear

import (
	"fmt"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// At 3 stacks: CRIT DMG only for the holder's part of a Stellar Swirl, and energy only then.
func TestWhitelakeFrostfeather(t *testing.T) {
	type contrib struct {
		ae *info.AttackEvent
		cd float64 // before the weapon
	}
	var contribs []contrib
	var energyStacks []int
	setup := func(c *core.Core) {
		c.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
			ae := args[1].(*info.AttackEvent)
			contribs = append(contribs, contrib{ae, ae.Snapshot.Stats[attributes.CD]})
		}, "test-contrib")
		c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
			if args[3].(string) != "whitelake-frostfeather-energy" {
				return
			}
			char := args[0].(*character.CharWrapper)
			n := 0
			for i := 1; i <= 3; i++ {
				if char.StatModIsActive(fmt.Sprintf("whitelake-frostfeather-atk-%v", i)) {
					n++
				}
			}
			energyStacks = append(energyStacks, n)
		}, "test-energy")
	}
	play(t, []member{
		{name: "odette", weapon: "whitelakefrostfeather"},
		{name: "sucrose", weapon: "apprenticesnotes"},
	}, "while 1 { odette skill, skill; sucrose attack:2, skill, attack:6; }", opts{setup: setup})

	bonus := [2]int{}
	for _, v := range contribs {
		diff := v.ae.Snapshot.Stats[attributes.CD] - v.cd
		if math.Abs(diff) < 1e-9 {
			continue
		}
		if math.Abs(diff-0.5) > 1e-9 {
			t.Errorf("CRIT DMG bonus %v, want 0.5", diff)
		}
		bonus[v.ae.Info.ActorIndex]++
	}
	if bonus[0] == 0 || bonus[1] != 0 {
		t.Errorf("parts of Stellar Swirl with the bonus: holder %v (want > 0), teammate %v (want 0)", bonus[0], bonus[1])
	}

	if len(energyStacks) == 0 {
		t.Error("no energy from the weapon")
	}
	// an anemo holder swirls with a single skill hit, at 1 stack
	play(t, []member{
		{name: "odette", weapon: "dullblade"},
		{name: "kazuha", weapon: "whitelakefrostfeather"},
	}, "odette skill; kazuha skill;", opts{setup: setup, seconds: 10})
	for i, n := range energyStacks {
		if n != 3 {
			t.Errorf("energy %v at %v stacks, want 3", i, n)
		}
	}
}
