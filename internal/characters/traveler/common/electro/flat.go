package electro

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// NewFlat is NewTraveler for the flat engine.
func NewFlat(s *flat.Sim, c *flat.Char, gender int) func() {
	c.EnergyMax = 80
	c.Flies = true // gcsim has no plunge of theirs
	common.FlatStory(s, c)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		amulets, most, made int
		particle            bool // of this cast
		snap                attributes.Stats
		next                int
		c6                  int
		c6Energy            bool
	}{})
	var (
		inBurst = s.PublicStatus("travelerelectroburst")
		amulet  = s.Key("abundance-amulet")
		c2Key   = s.Key("travelerelectro-c2")
	)
	c.Fields = map[string]func() int{"tags.generated": func() int { return st.made }}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hits" && k != "max_amulets" && k != "amulet_delay" {
				flat.Refuse("travelerelectro %v[%v]", a, k)
			}
		}
	}

	moves := common.FlatMoves{
		AttackFrames: attackFrames, AttackHitmarks: attackHitmarks, AttackHalt: attackHitlagHaltFrame,
		Hitboxes: attackHitboxes, Offsets: attackOffsets, FanAngles: attackFanAngles, Attack: attack,
		ChargeFrames: chargeFrames, ChargeHitmarks: chargeHitmarks, Charge: charge,
	}
	common.FlatTraveler(s, c, gender, moves)

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lightning Blade",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), nil, 0.1, 0.6)),
	}
	particle := func(*flat.Hit) {
		if !st.particle {
			st.particle = true
			s.QueueParticle(1, attributes.Electro, c.ParticleDelay)
		}
	}
	onBlade := func(*flat.Hit) {
		if st.amulets < st.most {
			st.amulets++
			st.made = st.amulets
		}
	}
	regen := skillRegen[c.Ref.Talents.Skill] // gcsim takes the next level here
	collect := flat.Fn(func(int) {
		if st.amulets <= 0 {
			return
		}
		x := s.ActiveChar()
		er := 0.20
		if asc >= 4 {
			er += c.NonExtraStat(attributes.ER) * .1
		}
		e := regen * float64(st.amulets)
		if cons >= 4 && x.Energy/x.EnergyMax < 0.35 {
			e *= 2
		}
		x.AddEnergy(e)
		if asc >= 1 && x != c {
			c.ReduceCD(action.ActionSkill, 90*st.amulets)
		}
		x.AddStatMod(flat.StatMod{Key: amulet, Dur: 360, Hitlag: true, Stat: attributes.ER, Extra: true, Val: er})
		st.amulets = 0
	})
	c.Skill = func(p flat.Params) flat.Anim {
		var snap attributes.Stats
		c.Snapshot(&aiSkill, &snap)
		hits := 1
		if v, ok := p["hits"]; ok {
			hits = min(v, 3)
		}
		st.amulets, st.particle, st.most = 0, false, 2
		if cons >= 1 {
			st.most = 3
		}
		if v, ok := p["max_amulets"]; ok {
			st.most = min(st.most, v)
		}
		for i := 0; i < hits; i++ {
			s.QueueAttackWithSnap(&aiSkill, &snap, c.Base.Level, skillHitmark, particle, onBlade)
		}
		s.After(collect, 0, max(p["amulet_delay"], 107))
		c.SetCDWithDelay(action.ActionSkill, 810, 20)
		return flat.AbilAnim(skillFrames[gender], skillFrames[gender][action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Bellowing Thunder",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   150,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	aiProc := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Falling Thunder",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burstTick[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2)),
	}
	wide := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2.5))
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, 0, burstHitmark)
		c.SetCDWithDelay(action.ActionBurst, 1200, 35)
		c.ConsumeEnergy(37)
		s.StatusAdd(inBurst, 720)
		c.Snapshot(&aiProc, &st.snap)
		return flat.AbilAnim(burstFrames[gender], burstFrames[gender][action.ActionSwap], action.BurstState)
	}
	procEnergy := burstRegen[c.TalentBurst()]
	onProc := func(*flat.Hit) { s.ActiveChar().AddEnergy(procEnergy) }
	var onC2, onC6 flat.CB
	if cons >= 2 {
		onC2 = func(*flat.Hit) { s.AddResistMod(c2Key, 480, attributes.Electro, -0.15) }
	}
	if cons >= 6 {
		onC6 = func(*flat.Hit) {
			if st.c6Energy {
				s.ActiveChar().AddEnergy(1)
				st.c6Energy = false
			}
		}
	}

	return func() {
		s.OnEnemyDamage(func(h *flat.Hit) {
			if h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra || h.ActorIndex != s.Active() ||
				s.StatusDuration(inBurst) == 0 || st.next > s.F {
				return
			}
			ai := aiProc
			if cons >= 6 {
				if st.c6Energy {
					ai.At = wide
				}
				if st.c6++; st.c6 >= 3 {
					ai.Mult *= 2
					st.c6, st.c6Energy = 0, true
				}
			}
			s.QueueAttackWithSnap(&ai, &st.snap, c.Base.Level, 1, onProc, onC2, onC6)
			st.next = s.F + 30
		})
	}
}
