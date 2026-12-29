package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

func TestScarletProofTriggersOnField(t *testing.T) {
	onField, offField, late := 0, 0, 0
	left, lastOff := 0, 0
	buffed := false
	play(t, []member{
		{name: "yaemiko", weapon: "apprenticesnotes"},
		{name: "odette", weapon: "dullblade"},
		{name: "sucrose", weapon: "apprenticesnotes", set: "scarletproof", count: 4},
		{name: "wriothesley", weapon: "apprenticesnotes"},
	}, `yaemiko skill:3; odette skill, skill; sucrose attack, skill, burst;
wriothesley skill, attack:5, attack:5, attack:5, attack:5, attack:5, attack:5, attack:5;`, opts{setup: func(c *core.Core) {
		c.Events.Subscribe(event.OnStellarSwirl, func(args ...any) {
			if args[1].(*info.AttackEvent).Info.ActorIndex != 2 {
				return
			}
			if c.Player.Active() == 2 {
				onField++
			} else {
				offField++
				lastOff = c.F
			}
		}, "test-swirl")
	}, tick: func(c *core.Core) {
		if c.Player.Active() == 2 {
			left = c.F
		}
		on := c.Player.ByIndex(2).StatModIsActive("scarletproof-4pc-cr")
		buffed = buffed || on
		if on && left > 0 && c.F > left+11*60 {
			late++
		}
	}})
	if onField == 0 || offField == 0 || lastOff < left+2*60 {
		t.Fatalf("Stellar Swirls: %v on field, %v off field, the last %v frames after the swap", onField, offField, lastOff-left)
	}
	if !buffed {
		t.Error("no buff from the on-field reaction")
	}
	if late != 0 {
		t.Errorf("the buff is refreshed off field: still active %v frames later than 11s after the swap", late)
	}
}
