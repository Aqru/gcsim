package kachina

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	twirlyPoints   = 60
	twirlyMinimum  = 0.2 // with this many points or less Turbo Twirly disappears
	slamCost       = 10
	dismountCost   = 2
	slamInterval   = 2 * 60
	slamDelay      = 12
	rideInterval   = 13 // riding costs 60 points in 13s
	twirlyRadius   = 4
	twirlyFieldRad = 5.2 // inside the Turbo Drill Field

	particleICDKey = "kachina-particle-icd"
)

// twirly is Turbo Twirly on its own, a Geo Construct
type twirly struct {
	c   *char
	src int
	pos info.Point
	dir info.Point
}

func (t *twirly) OnDestruct() {
	if t.c.twirly == t {
		t.c.twirly = nil
		t.c.endNightsoul()
	}
}
func (t *twirly) Key() int                         { return t.src }
func (t *twirly) Type() construct.GeoConstructType { return construct.GeoConstructKachinaSkill }
func (t *twirly) Expiry() int                      { return t.src + 999*60 }
func (t *twirly) IsLimited() bool                  { return true }
func (t *twirly) Count() int                       { return 1 }
func (t *twirly) Direction() info.Point            { return t.dir }
func (t *twirly) Pos() info.Point                  { return t.pos }

func (c *char) twirlyActive() bool { return c.mounted || c.twirly != nil }

func (c *char) twirlyInit() {
	// swapping out leaves Turbo Twirly working on its own
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		if args[0].(int) == c.Index() && c.mounted {
			c.mounted = false
			c.placeTwirly(c.Core.Combat.Player().Pos())
		}
	}, "kachina-exit")
}

func (c *char) placeTwirly(pos info.Point) {
	if c.nightsoulState.Points() <= twirlyMinimum {
		c.endNightsoul()
		return
	}
	t := &twirly{c: c, src: c.Core.F, pos: pos, dir: c.Core.Combat.Player().Direction()}
	c.twirly = t
	c.Core.Constructs.New(t, false)
	c.Core.Tasks.Add(func() { c.slam(t) }, slamInterval+slamDelay)
}

// removeTwirly takes Turbo Twirly away without ending Nightsoul's Blessing
func (c *char) removeTwirly() {
	t := c.twirly
	if t == nil {
		return
	}
	c.twirly = nil
	c.Core.Constructs.Destroy(t.src)
}

func (c *char) slam(t *twirly) {
	if c.twirly != t {
		return
	}
	ai := c.slamInfo("Turbo Twirly (Independent)", skillIndependent[c.TalentLvlSkill()])
	ai.IsDeployable = true
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(t.pos, nil, c.slamRadius(t.pos)), 0, 0, c.particleCB)
	c.spend(slamCost)
	c.Core.Tasks.Add(func() { c.slam(t) }, slamInterval)
}

func (c *char) slamInfo(abil string, mult float64) info.AttackInfo {
	ai := info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             abil,
		AttackTag:        attacks.AttackTagElementalArt,
		AdditionalTags:   []attacks.AttackTag{attacks.AttackTagNightsoul},
		ICDTag:           attacks.ICDTagElementalArt,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeBlunt,
		Element:          attributes.Geo,
		Durability:       25,
		Mult:             mult,
		UseDef:           true,
		HitlagFactor:     0.01,
		HitlagHaltFrames: 0.02 * 60,
	}
	if c.Base.Ascension >= 4 {
		ai.FlatDmg = 0.2 * c.TotalDef(false)
	}
	return ai
}

func (c *char) slamRadius(pos info.Point) float64 {
	if c.inField(pos) {
		return twirlyFieldRad
	}
	return twirlyRadius
}

func (c *char) spend(points float64) {
	c.nightsoulState.ConsumePoints(points)
	if c.nightsoulState.Points() <= twirlyMinimum {
		c.endNightsoul()
	}
}

func (c *char) endNightsoul() {
	c.mounted = false
	c.removeTwirly()
	if c.nightsoulState.HasBlessing() {
		c.nightsoulState.ClearPoints()
		c.nightsoulState.ExitBlessing()
	}
}

func (c *char) mount() {
	c.removeTwirly()
	c.mounted = true
	c.rideSrc = c.Core.F
	c.ride(c.rideSrc)
}

// ride spends points while Kachina is riding, except during her slams and her burst
func (c *char) ride(src int) {
	c.Core.Tasks.Add(func() {
		if c.rideSrc != src || !c.mounted {
			return
		}
		switch c.Core.Player.CurrentState() {
		case action.NormalAttackState, action.BurstState:
		default:
			c.spend(1)
		}
		c.ride(src)
	}, rideInterval)
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy || c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, 0.2*60, false)
	if c.Core.Rand.Float64() < 0.667 {
		c.Core.QueueParticle(c.Base.Key.String(), 1, attributes.Geo, c.ParticleDelay)
	}
}
