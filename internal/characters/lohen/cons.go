package lohen

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c2Key    = "lohen-evilsbane-blade"
	c2ICDKey = "lohen-c2-icd"
	c4Key    = "lohen-c4"
	c6ICDKey = "lohen-c6-icd"
)

// c2Gain gives Evilsbane Blade for 4s, once every 4s
func (c *char) c2Gain() {
	if c.Base.Cons < 2 || c.StatusIsActive(c2ICDKey) {
		return
	}
	c.AddStatus(c2ICDKey, 4*60, true)
	c.AddStatus(c2Key, 4*60, true)
}

// c2CB is for Normal and Charged Attacks in the mode
func (c *char) c2CB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if !c.StatusIsActive(c2Key) || !c.StatusIsActive(skillKey) {
		return
	}
	c.DeleteStatus(c2Key)

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Evilsbane Blade (C2)",
		AttackTag:  attacks.AttackTagNone, // has a tag of its own
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       5,
	}
	c.Core.QueueAttack(ai, combat.NewBoxHitOnTarget(c.Core.Combat.Player(), nil, 5.5, 5.5), 0, 0)

	m := make([]float64, attributes.EndStatType)
	m[attributes.EM] = 200
	for _, char := range c.Core.Player.Chars() {
		if char.Index() == c.Index() {
			continue
		}
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag("lohen-c2-em", 8*60),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				return m
			},
		})
	}
}

func (c *char) c4OnMode() {
	if c.Base.Cons < 4 {
		return
	}
	if c.Energy < c.EnergyMax {
		c.AddEnergy(c4Key, 15)
		return
	}
	c.AddStatus(c4Key, 15*60, true)
}

func (c *char) c4OnBurst() {
	if c.Base.Cons < 4 {
		return
	}
	if c.StatusIsActive(skillKey) {
		c.will = c.maxWill()
	}
	if c.StatusIsActive(c4Key) {
		c.DeleteStatus(c4Key)
		c.AddEnergy(c4Key, 15)
	}
}

func (c *char) c6Ready() bool {
	return c.Base.Cons >= 6 && c.StatusIsActive(skillKey) && !c.StatusIsActive(c6ICDKey)
}

// c6Refill follows a special skill or a burst in the mode, once every 7s
func (c *char) c6Refill() {
	if !c.c6Ready() || c.raidsUsed >= c.maxRaids() {
		return
	}
	c.AddStatus(c6ICDKey, 7*60, true)
	c.joy = joyMax
	c.c6ExtraRaid = true
}

func (c *char) c6Extend() {
	if !c.c6ExtraRaid || !c.StatusIsActive(skillKey) {
		return
	}
	c.c6ExtraRaid = false
	c.ExtendStatus(skillKey, 1.25*60)
}

// c6CritDMG is for special skills and bursts in the mode
func (c *char) c6CritDMG() float64 {
	if c.Base.Cons < 6 || !c.StatusIsActive(skillKey) {
		return 0
	}
	return 1.75
}
