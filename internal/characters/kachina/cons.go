package kachina

import (
	"github.com/genshinsim/gcsim/internal/template/crystallize"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1Key    = "kachina-c1"
	c1ICDKey = "kachina-c1-icd"
	c4Key    = "kachina-c4"
	c6Key    = "kachina-c6"
	c6ICDKey = "kachina-c6-icd"
)

var c4Def = []float64{0, 0.08, 0.12, 0.16, 0.2}

func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}
	restore := func() {
		if c.StatusIsActive(c1ICDKey) {
			return
		}
		c.AddStatus(c1ICDKey, 5*60, false)
		c.AddEnergy(c1Key, 3)
	}
	c.Core.Events.Subscribe(event.OnShielded, func(args ...any) {
		if args[0].(shield.Shield).Type() == shield.Crystallize {
			restore()
		}
	}, c1Key+"-shard")
	c.Core.Events.Subscribe(event.OnLunarCrystallize, func(args ...any) { restore() }, c1Key+"-lunar")
}

// c1Absorb picks up the shards around her
func (c *char) c1Absorb() {
	if c.Base.Cons < 1 {
		return
	}
	area := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 10)
	for _, g := range c.Core.Combat.Gadgets() {
		if shard, ok := g.(*crystallize.Shard); ok && shard.IsWithinArea(area) {
			shard.AddShieldKillShard()
		}
	}
}

func (c *char) c2OnBurst() {
	if c.Base.Cons < 2 {
		return
	}
	if !c.nightsoulState.HasBlessing() {
		c.nightsoulState.EnterBlessing(0)
	}
	c.nightsoulState.GeneratePoints(20)
}

// c4Tick checks the field every 0.5s; the bonus stays for 1s
func (c *char) c4Tick(src int) {
	if c.Base.Cons < 4 || c.fieldSrc != src || !c.StatusIsActive(fieldKey) {
		return
	}
	area := combat.NewCircleHitOnTarget(c.fieldCenter, nil, fieldRadius)
	if n := min(len(c.Core.Combat.EnemiesWithinArea(area, nil)), 4); n > 0 && c.inField(c.Core.Combat.Player().Pos()) {
		m := make([]float64, attributes.EndStatType)
		m[attributes.DEFP] = c4Def[n]
		c.Core.Player.ActiveChar().AddStatMod(character.StatMod{
			Base:         modifier.NewBase(c4Key, 60),
			AffectedStat: attributes.DEFP,
			Amount:       func() []float64 { return m },
		})
	}
	c.Core.Tasks.Add(func() { c.c4Tick(src) }, 30)
}

// The active character losing a shield, by damage, time or a new shield of the same kind, sets off a hit
func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	type key struct {
		typ    shield.Type
		target int
	}
	alive := make(map[key]bool)
	lost := func(target int) {
		if (target != -1 && target != c.Core.Player.Active()) || c.StatusIsActive(c6ICDKey) {
			return
		}
		c.AddStatus(c6ICDKey, 5*60, false)
		c.Core.QueueAttack(info.AttackInfo{
			ActorIndex:       c.Index(),
			Abil:             "This Time, I've Gotta Win",
			AttackTag:        attacks.AttackTagNone,
			ICDTag:           attacks.ICDTagNone,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeBlunt,
			Element:          attributes.Geo,
			Durability:       25,
			Mult:             2,
			UseDef:           true,
			HitlagFactor:     0.01,
			HitlagHaltFrames: 0.02 * 60,
			IsDeployable:     true,
		}, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6), 0, 0)
	}
	c.Core.Events.Subscribe(event.OnShielded, func(args ...any) {
		s := args[0].(shield.Shield)
		k := key{s.Type(), s.ShieldTarget()}
		if alive[k] {
			lost(k.target)
		}
		alive[k] = true
	}, c6Key+"-replaced")
	c.Core.Events.Subscribe(event.OnShieldBreak, func(args ...any) {
		s := args[0].(shield.Shield)
		delete(alive, key{s.Type(), s.ShieldTarget()})
		lost(s.ShieldTarget())
	}, c6Key+"-lost")
}
