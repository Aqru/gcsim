package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
)

func TestTheBellOnlyWhenHolderIsHit(t *testing.T) {
	var other, holder bool
	play(t, []member{
		{name: "bennett", weapon: "dullblade"},
		{name: "chongyun", weapon: "thebell"},
	}, "wait(60); chongyun attack; wait(120);", opts{seconds: 5, tick: func(c *core.Core) {
		switch c.F {
		case 30: // bennett on field
			c.Player.Drain(info.DrainInfo{ActorIndex: 0, Abil: "test", Amount: 100, External: true})
			other = c.Player.Shields.Get(shield.Bell) != nil
		case 150: // chongyun on field
			c.Player.Drain(info.DrainInfo{ActorIndex: 1, Abil: "test", Amount: 100, External: true})
			holder = c.Player.Shields.Get(shield.Bell) != nil
		}
	}})
	if other {
		t.Error("a hit on bennett gave chongyun the shield")
	}
	if !holder {
		t.Error("a hit on chongyun gave no shield")
	}
}
