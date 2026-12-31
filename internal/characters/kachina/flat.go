package kachina

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Kachina, newFlat, "57037de37e01ef83") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	const ( // where Turbo Twirly slams
		atPlayer = iota
		atField
		ridden
		nPlace
	)
	st := flat.Keep(s, &struct {
		id          int // of the last Turbo Twirly
		twirly      int // id of the one on its own, 0 for none
		key, place  int // of that one
		mounted     bool
		ride, field int
		shielded    [info.MaxChars + 1]uint64 // types of the shields by whom they are for, everybody first
	}{})
	var (
		ns      = c.NewNightsoul()
		partICD = s.Key(particleICDKey)
		fieldK  = s.Key(fieldKey)
		c1ICD   = s.Key(c1ICDKey)
		c6ICD   = s.Key(c6ICDKey)
		a1Mod   = flat.StatMod{Key: s.Key(a1Key), Dur: 12 * 60, Hitlag: true, Stat: attributes.GeoP, Val: 0.2}
		c4Mod   = flat.StatMod{Key: s.Key(c4Key), Dur: 60, Stat: attributes.DEFP, Val: c4Def[1]}
	)
	ns.Max = twirlyPoints
	active := func() bool { return st.mounted || st.twirly != 0 }
	field := func(f func() bool) func() int {
		return func() int {
			if f() {
				return 1
			}
			return 0
		}
	}
	c.Fields = map[string]func() int{
		"nightsoul.state": field(ns.HasBlessing),
		"mounted":         field(func() bool { return st.mounted }),
		"twirly":          field(active),
	}
	c.Numbers = map[string]func() float64{"nightsoul.points": ns.Points}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" && k != "recast" {
				flat.Refuse("kachina %v[%v]", a, k)
			}
		}
	}
	c.ReadyWith = func(a action.Action, p flat.Params) (ready, known bool) {
		if a == action.ActionSkill && p["recast"] != 0 {
			return active(), true
		}
		return false, false
	}
	c.Blocked = func(a action.Action) bool { return a == action.ActionSkill && active() }
	errDash := errors.New("kachina cannot dash while riding Turbo Twirly")
	c.Invalid = func(next action.Action) error {
		if st.mounted {
			switch next {
			case action.ActionCharge:
				return player.ErrInvalidChargeAction
			case action.ActionDash:
				return errDash
			}
		}
		return nil
	}

	// Turbo Twirly
	dir := s.Player().Direction()
	center := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 2.5}, dir)
	places := [nPlace]info.Point{s.Player().Pos(), center, info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 0.35}, dir)}
	var sites [nPlace]*flat.Site
	var slams [nPlace][2]flat.Info // outside and inside of the field, in which all the places are
	for i, pos := range places {
		sites[i] = s.NewSite(pos, dir)
		for j, r := range [...]float64{twirlyRadius, twirlyFieldRad} {
			ai := flat.Info{
				ActorIndex:       c.Index,
				Abil:             "Turbo Twirly (Independent)",
				AttackTag:        attacks.AttackTagElementalArt,
				ExtraTag:         attacks.AttackTagNightsoul,
				ICDTag:           attacks.ICDTagElementalArt,
				StrikeType:       attacks.StrikeTypeBlunt,
				Element:          attributes.Geo,
				Durability:       25,
				Mult:             skillIndependent[c.TalentSkill()],
				UseDef:           true,
				HitlagFactor:     0.01,
				HitlagHaltFrames: 0.02 * 60,
				IsDeployable:     true,
				At:               s.Pattern(combat.NewCircleHitOnTarget(pos, nil, r)),
			}
			if i == ridden {
				ai.Abil = "Turbo Twirly (Mounted)"
				ai.Mult = skillMounted[c.TalentSkill()]
				ai.IsDeployable = false
			}
			slams[i][j] = ai
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.2*60, false)
		if s.Rand.Float64() < 0.667 {
			s.QueueParticle(1, attributes.Geo, c.ParticleDelay)
		}
	}
	hit := func(place int) {
		in := 0
		if c.StatusIsActive(fieldK) {
			in = 1
		}
		ai := slams[place][in]
		if asc >= 4 {
			ai.FlatDmg = 0.2 * c.TotalDef()
		}
		s.QueueAttack(&ai, 0, 0, particle)
	}
	remove := func() {
		if st.twirly != 0 {
			st.twirly = 0
			s.Demolish(st.key)
		}
	}
	end := func() {
		st.mounted = false
		remove()
		if ns.HasBlessing() {
			ns.Clear()
			ns.ExitBlessing()
		}
	}
	spend := func(x float64) {
		ns.Consume(x)
		if ns.Points() <= twirlyMinimum {
			end()
		}
	}
	gone := flat.Fn(func(key int) {
		if st.twirly != 0 && st.key == key {
			st.twirly = 0
			end()
		}
	})
	var slam, ride flat.Fn
	slam = func(id int) {
		if st.twirly != id {
			return
		}
		hit(st.place)
		spend(slamCost)
		s.After(slam, id, slamInterval)
	}
	put := func(place int) {
		if ns.Points() <= twirlyMinimum {
			end()
			return
		}
		st.id++
		st.twirly, st.key, st.place = st.id, s.F, place
		s.Build(flat.Construct{Type: construct.GeoConstructKachinaSkill, Key: s.F, Expiry: s.F + 999*60, At: sites[place], Over: gone}, false)
		s.After(slam, st.id, slamInterval+slamDelay)
	}
	ride = func(src int) {
		if st.ride != src || !st.mounted {
			return
		}
		if x := s.State(); x != action.NormalAttackState && x != action.BurstState {
			spend(1)
		}
		s.After(ride, src, rideInterval)
	}
	absorb := func() {
		if cons >= 1 {
			s.PickUpAll(10)
		}
	}
	mount := func() {
		remove()
		st.mounted, st.ride = true, s.F
		s.After(ride, s.F, rideInterval)
		absorb()
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for i, mult := range attack[n] {
			ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: 0.5}, 2, 270) // as in attackArea
			switch {
			case n == 1 && i == 0:
				ap = combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.3}, 1.8, 2.5)
			case n == 2:
				ap = combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.4}, 2.3)
			case n == 3:
				ap = combat.NewBoxHitOnTarget(s.Player(), nil, 1.8, 4)
			}
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
				CanBeDefenseHalted: attackDefHalt[n],
				At:                 s.Pattern(ap),
			})
		}
	}
	ram := flat.Fn(func(int) {
		hit(ridden)
		spend(slamCost)
	})
	c.Attack = func(flat.Params) (a flat.Anim) {
		n := c.NormalCounter
		if st.mounted {
			c.QueueTask(ram, 0, mountedHitmarks[n])
			a = c.NormalAnim(mountedFrames, mountedHitmarks[n])
		} else {
			for i, h := range attackHitmarks[n] {
				s.QueueAttack(&normals[n][i], h, h)
			}
			a = c.NormalAnim(attackFrames, attackHitmarks[n][len(attackHitmarks[n])-1])
		}
		c.AdvanceNormal()
		return a
	}
	aiCharge := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Charge",
		AttackTag:    attacks.AttackTagExtra,
		ICDTag:       attacks.ICDTagExtraAttack,
		ICDGroup:     attacks.ICDGroupPoleExtraAttack,
		StrikeType:   attacks.StrikeTypeSpear,
		Element:      attributes.Physical,
		Durability:   25,
		Mult:         charge[c.TalentAttack()],
		HitlagFactor: 0.01,
		IsDeployable: true,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3.5)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionSwap], action.ChargeAttackState)
	}

	// skill
	appear := flat.Fn(func(hold int) {
		ns.Enter(twirlyPoints, -1)
		if hold != 0 {
			mount()
			return
		}
		put(atPlayer)
	})
	getOn := flat.Fn(func(int) {
		if st.twirly != 0 {
			mount()
		}
	})
	c.Skill = func(p flat.Params) flat.Anim {
		if p["recast"] == 0 {
			c.QueueTask(appear, p["hold"], skillStart)
			c.SetCDWithDelay(action.ActionSkill, skillCD, skillStart)
			return flat.AbilAnim(skillFrames, skillFrames[action.ActionBurst], action.SkillState)
		}
		if st.mounted {
			st.mounted = false
			spend(dismountCost)
			if ns.HasBlessing() {
				put(atPlayer)
			}
			absorb()
		} else {
			c.QueueTask(getOn, 0, recastStart)
		}
		return flat.AbilAnim(skillRecastFrames, skillRecastFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Time to Get Serious!",
		AttackTag:        attacks.AttackTagElementalBurst,
		StrikeType:       attacks.StrikeTypeBlunt,
		Element:          attributes.Geo,
		Durability:       25,
		Mult:             burst[c.TalentBurst()],
		UseDef:           true,
		HitlagFactor:     0.05,
		HitlagHaltFrames: 0.02 * 60,
		At:               s.Pattern(combat.NewCircleHitOnTarget(center, nil, fieldRadius)),
	}
	near := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(center, nil, fieldRadius), nil) != nil
	var c4 flat.Fn
	c4 = func(src int) {
		if cons < 4 || st.field != src || !c.StatusIsActive(fieldK) {
			return
		}
		if near {
			s.ActiveChar().AddStatMod(c4Mod)
		}
		s.After(c4, src, 30)
	}
	drill := flat.Fn(func(int) {
		s.QueueAttack(&aiBurst, 0, 0)
		st.field = s.F
		c.AddStatus(fieldK, fieldDur, false)
		c4(s.F)
		if !st.mounted && ns.HasBlessing() {
			put(atField)
		}
		absorb()
	})
	c.Burst = func(flat.Params) flat.Anim {
		remove()
		if cons >= 2 {
			if !ns.HasBlessing() {
				ns.Enter(0, -1)
			}
			ns.Generate(20)
		}
		c.QueueTask(drill, 0, burstHitmark)
		c.SetCDWithDelay(action.ActionBurst, burstCD, 1)
		c.ConsumeEnergy(4)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	aiC6 := aiBurst
	aiC6.Abil = "This Time, I've Gotta Win"
	aiC6.AttackTag = attacks.AttackTagNone
	aiC6.Mult = 2
	aiC6.HitlagFactor = 0.01
	aiC6.IsDeployable = true
	aiC6.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6))

	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index && st.mounted {
				st.mounted = false
				put(atPlayer)
			}
		})
		if asc >= 1 {
			s.OnNightsoulBurst(func(*flat.Hit) { c.AddStatMod(a1Mod) })
		}
		if cons >= 1 {
			restore := func() {
				if !c.StatusIsActive(c1ICD) {
					c.AddStatus(c1ICD, 5*60, false)
					c.AddEnergy(3)
				}
			}
			s.OnShielded(func(x *flat.Shield) {
				if x.Type == shield.Crystallize {
					restore()
				}
			})
			s.OnReact(func(*flat.Hit) { restore() }, flat.LunarCrystallize)
		}
		if cons < 6 {
			return
		}
		lost := func(target int) {
			if target != -1 && target != s.Active() || c.StatusIsActive(c6ICD) {
				return
			}
			c.AddStatus(c6ICD, 5*60, false)
			s.QueueAttack(&aiC6, 0, 0)
		}
		s.OnShielded(func(x *flat.Shield) {
			if st.shielded[x.Target+1]>>x.Type&1 != 0 {
				lost(x.Target)
			}
			st.shielded[x.Target+1] |= 1 << x.Type
		})
		s.OnShieldBreak(func(x *flat.Shield) {
			st.shielded[x.Target+1] &^= 1 << x.Type
			lost(x.Target)
		})
	}
}
