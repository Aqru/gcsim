package danica

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1ICDKey   = "danica-c1-icd"
	c2Key      = "danica-c2"
	c2EdictKey = "danica-cleansing-edict"
	c2Stacks   = 10
	c4Key      = "danica-c4"
	c4ICDKey   = "danica-c4-icd"
	c6Key      = "danica-c6"
)

func (c *char) c1OnSpecial() {
	if c.Base.Cons < 1 || c.StatusIsActive(c1ICDKey) {
		return
	}
	c.AddStatus(c1ICDKey, 14*60, true)
	c.AddEnergy("danica-c1", 20)
}

// c1FormalMult: the burst's enhancements for the given form are multiplied by this
func (c *char) c1FormalMult(f formState) float64 {
	switch {
	case c.Base.Cons < 1:
		return 1
	case f == formCleaner:
		return 2.2
	default:
		return 2
	}
}

// Danica can use Will to Protect once without Will to Cleanse on entering combat. A sim is one combat.
func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	c.c2EntryReady = true
	c.c2Chorus = make([]int, len(c.Core.Player.Chars()))

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}
		i := atk.Info.ActorIndex
		if i < 0 || i >= len(c.c2Chorus) {
			return
		}
		cost, bonus := 1, 0.8
		if i == c.Index() && c.form == formCleaner {
			cost, bonus = 2, 5.0
		}
		if c.c2Chorus[i] < cost {
			return
		}
		c.c2Chorus[i] -= cost
		atk.Info.FlatDmg += bonus * c.TotalAtk()
	}, c2Key)
}

func (c *char) c2TakeEntry() bool {
	if !c.c2EntryReady {
		return false
	}
	c.c2EntryReady = false
	c.AddStatus(c2EdictKey, 6*60, true)
	return true
}

func (c *char) c2HoldAttack() action.Info {
	c.DeleteStatus(c2EdictKey)
	return c.purge(true)
}

func (c *char) c2ResetChorus() {
	for i := range c.c2Chorus {
		c.c2Chorus[i] = c2Stacks
	}
}

func (c *char) c2ClearChorus() {
	for i := range c.c2Chorus {
		c.c2Chorus[i] = 0
	}
}

func (c *char) c4Init() {
	if c.Base.Cons < 4 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct || atk.Info.ActorIndex != c.Core.Player.Active() {
			return
		}
		if c.Core.Player.Shields.Get(shield.DanicaSkill) == nil || c.StatusIsActive(c4ICDKey) {
			return
		}
		c.AddStatus(c4ICDKey, 3.5*60, true)
		for i, char := range c.Core.Player.Chars() {
			if i != c.Core.Player.Active() {
				char.AddEnergy(c4Key, 3)
			}
		}
	}, c4Key)
}

func (c *char) c4OnPurge() {
	if c.Base.Cons < 4 {
		return
	}
	c.newShield()
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		atk := args[0].(*info.AttackEvent)
		if atk.Info.AttackTag == attacks.AttackTagDirectStellarConduct && c.anchorActive() {
			atk.Info.Elevation += 0.15
		}
	}, c6Key)

	for i, char := range c.Core.Player.Chars() {
		char.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase(c6Key+"-guard", -1),
			Amount: func(ai info.AttackInfo) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarConduct || c.form != formGuard || c.Core.Player.Active() != i {
					return 0
				}
				return min(c.TotalAtk()/1000*0.1, 0.4)
			},
		})
	}
}

// c6Purge adds the Cleaner form's CRIT, for Will to Purge only
func (c *char) c6Purge(snap *info.Snapshot) {
	if c.Base.Cons < 6 {
		return
	}
	atk := c.TotalAtk() / 500
	snap.Stats[attributes.CR] += min(atk*0.025, 0.1)
	snap.Stats[attributes.CD] += min(atk*0.25, 1)
}
