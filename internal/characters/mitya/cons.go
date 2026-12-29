package mitya

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1Key    = "mitya-c1"
	c1ICDKey = "mitya-c1-icd"
	c2Key    = "mitya-c2"
	c4Key    = "mitya-c4"
	c6Key    = "mitya-c6"
)

func (c *char) c1OnSkill() {
	if c.Base.Cons < 1 {
		return
	}
	c.addBeacon()
}

func (c *char) c1OnBeacon() {
	if c.Base.Cons < 1 || c.StatusIsActive(c1ICDKey) {
		return
	}
	c.AddStatus(c1ICDKey, 8*60, true)
	c.AddEnergy(c1Key, 10)
}

// While the Detection Core is present, the active character's CRIT DMG is increased by 40%;
func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.CD] = 0.4
	for _, char := range c.Core.Player.Chars() {
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(c1Key, -1),
			AffectedStat: attributes.CD,
			Amount: func() []float64 {
				if c.core == coreNone || c.Core.Player.Active() != char.Index() {
					return nil
				}
				return m
			},
		})
	}
}

func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}

	m := make([]float64, attributes.EndStatType)
	for _, char := range c.Core.Player.Chars() {
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(c2Key, -1),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				switch c.core {
				case coreSteady:
					m[attributes.EM] = 123
				case coreOverloaded:
					if c.Core.Player.Active() != char.Index() {
						return nil
					}
					m[attributes.EM] = 234
				default:
					return nil
				}
				return m
			},
		})
	}
}

// c2OnField shreds while the field carried with the beacons is there
func (c *char) c2OnField() {
	if c.Base.Cons < 2 || c.c2Ticking {
		return
	}
	c.c2Ticking = true
	c.c2Ticker()
}

func (c *char) c2Ticker() {
	if !c.StatusIsActive(beaconKey) {
		c.c2Ticking = false
		return
	}
	c.Core.Tasks.Add(c.c2Ticker, 60)
	c.c2Shred()
}

func (c *char) c2Shred() {
	if c.Base.Cons < 2 || c.core == coreNone || !c.StatusIsActive(beaconKey) {
		return
	}

	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 15) // the field
	for _, t := range c.Core.Combat.EnemiesWithinArea(ap, nil) {
		e, ok := t.(*enemy.Enemy)
		if !ok {
			continue
		}
		for _, ele := range []attributes.Element{attributes.Cryo, attributes.Electro} {
			e.AddResistMod(info.ResistMod{
				Base:  modifier.NewBaseWithHitlag(c2Key+"-"+ele.String(), 2*60),
				Ele:   ele,
				Value: -0.2,
			})
		}
	}
}

func (c *char) c4OnConsume(bySteadyCore bool) {
	if c.Base.Cons < 4 {
		return
	}
	c.c4Consumed++
	if c.c4Consumed < 5 {
		return
	}
	c.c4Consumed = 0

	mult := 3.0
	if bySteadyCore || c.core == coreSteady {
		mult *= c.c6SteadyMult()
	}
	c.stellarHit("Mitya C4", mult, c.coreArea(), 0)
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}

	c.Core.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		atk := args[0].(*info.AttackEvent)

		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}

		atk.Info.Elevation += 0.2
	}, c6Key)
}

// c6SteadyMult is for everything the Steady State core does
func (c *char) c6SteadyMult() float64 {
	if c.Base.Cons < 6 {
		return 1
	}
	return 1.15
}

func (c *char) c6OnConsume() {
	if c.Base.Cons < 6 || c.core != coreOverloaded {
		return
	}
	if c.Core.Combat.Rand.Float64() < 0.34 {
		c.addBeacon()
	}
}
