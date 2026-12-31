package tartaglia

import (
	"errors"
	"fmt"
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Tartaglia, newFlat, "027c5097cd951434") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 9
	flat.Keep(s, &c.N0Xingqiu)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		cast  int // the frame he took the blades
		c4Src int
		reset bool // c6: the next change of the stance resets the cooldown
	}{})
	var (
		melee    = s.Key(meleeKey)
		partICD  = s.Key(particleICDKey)
		riptide  = s.Key(riptideKey)
		flashICD = s.Key(riptideFlashICDKey)
		slashICD = s.Key(riptideSlashICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionCharge && k == "hitWeakPoint":
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("tartaglia %v[%v=%v]", a, k, v)
			}
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge {
			return 20
		}
		return -1
	}
	c.Invalid = func(next action.Action) error {
		if next == action.ActionCharge {
			if _, last := s.LastAction(); last != action.ActionAttack {
				return player.ErrInvalidChargeAction
			}
		}
		return nil
	}

	// riptide
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 3*60, true)
			s.QueueParticle(1, attributes.Hydro, c.ParticleDelay)
		}
	}
	aiFlash := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Riptide Flash",
		AttackTag:  attacks.AttackTagNormal,
		ICDTag:     attacks.ICDTagTartagliaRiptideFlash,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       rtFlash[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3)),
	}
	aiSlash := aiFlash
	aiSlash.Abil, aiSlash.AttackTag, aiSlash.ICDTag = "Riptide Slash", attacks.AttackTagElementalArt, attacks.ICDTagNone
	aiSlash.Mult = rtSlash[c.TalentSkill()]
	aiBlast := aiSlash
	aiBlast.Abil, aiBlast.AttackTag, aiBlast.StrikeType = "Riptide Blast", attacks.AttackTagElementalBurst, attacks.StrikeTypeDefault
	aiBlast.Durability, aiBlast.Mult = 50, rtBlast[c.TalentBurst()]
	aiBlast.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 5))
	flash := func() {
		for range 3 {
			s.QueueAttack(&aiFlash, 1, 1, particle)
		}
	}
	slash := func() { s.QueueAttack(&aiSlash, 1, 1, particle) }
	const c4Every = 60 * 3.9
	var c4 flat.Fn
	c4 = func(src int) {
		if st.c4Src != src || !s.EnemyStatusIsActive(riptide) {
			return
		}
		if c.StatusIsActive(melee) {
			slash()
		} else {
			flash()
		}
		s.QueueEnemyTask(c4, src, c4Every)
	}
	dur := 10 * 60
	if asc >= 1 {
		dur += 8 * 60
	}
	apply := func(*flat.Hit) {
		if cons >= 4 && !s.EnemyStatusIsActive(riptide) {
			st.c4Src = s.F
			s.QueueEnemyTask(c4, s.F, c4Every)
		}
		s.EnemyStatus(riptide, dur, true)
	}
	onFlash := func(h *flat.Hit) {
		if h.Element != attributes.Hydro || !s.EnemyStatusIsActive(riptide) || s.EnemyStatusIsActive(flashICD) {
			return
		}
		s.EnemyStatus(flashICD, 42, true)
		flash()
	}
	onSlash := func(*flat.Hit) {
		if !c.StatusIsActive(melee) || !s.EnemyStatusIsActive(riptide) || s.EnemyStatusIsActive(slashICD) {
			return
		}
		s.EnemyStatus(slashICD, 90, true)
		slash()
	}
	onBlast := func(*flat.Hit) {
		if !s.EnemyStatusIsActive(riptide) || s.EnemyStatusIsActive(slashICD) {
			return
		}
		s.QueueAttack(&aiBlast, 1, 1)
		s.EnemyDeleteStatus(riptide)
	}
	var onA4 flat.CB
	if asc >= 4 {
		onA4 = func(h *flat.Hit) {
			if h.Crit {
				apply(h)
			}
		}
	}

	// attack
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	var normals [normalHitNum]flat.Info
	var blades [normalHitNum][]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         box,
		}
		for i, mult := range attackE[n] {
			off, hb := info.Point{Y: meleeOffsets[n][i]}, meleeHitboxes[n][i]
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Hydro,
				Durability:         25,
				HitlagFactor:       0.01,
				CanBeDefenseHalted: true,
				Mult:               mult[c.TalentSkill()],
				HitlagHaltFrames:   meleeHitlagHaltFrames[n][i] * 60,
			}
			if n == 5 && i == 0 {
				ai.StrikeType = attacks.StrikeTypeSpear
				ai.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), off, hb[0], hb[1]))
			} else {
				ai.At = s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), off, hb[0], meleeFanAngles[n]))
			}
			blades[n] = append(blades[n], ai)
		}
	}
	strike := flat.Fn(func(x int) { s.QueueAttack(&blades[x>>1][x&1], 0, 0, onA4, onSlash) })
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		var a flat.Anim
		if c.StatusIsActive(melee) {
			c.N0Xingqiu = 12
			marks := meleeHitmarks[n]
			for i, m := range marks {
				c.QueueTask(strike, n<<1|i, m)
			}
			a = c.NormalAnim(meleeFrames, marks[len(marks)-1])
		} else {
			c.N0Xingqiu = 9
			m := attackHitmarks[n]
			s.QueueAttack(&normals[n], m, m+travelOf(p))
			a = c.NormalAnim(attackFrames, m)
		}
		c.AdvanceNormal()
		return a
	}

	// charge
	charges := make([]flat.Info, len(eCharge))
	for i := range charges {
		charges[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charged Attack %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagExtraAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Hydro,
			Durability: 25,
			Mult:       eCharge[i][c.TalentSkill()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.2)),
		}
	}
	errCharge := errors.New("charge called when not in melee stance")
	c.Charge = func(p flat.Params) flat.Anim {
		if !c.StatusIsActive(melee) {
			s.Fail(errCharge)
			return flat.Anim{}
		}
		for i := range charges {
			charges[i].HitWeakPoint = p["hitWeakPoint"] != 0 // the hit takes a copy
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i], onA4, onSlash)
		}
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionDash], action.ChargeAttackState)
	}

	// aim
	var aims [2]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Hydro,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0] = aims[1]
	aims[0].Abil, aims[0].Element, aims[0].Mult = "Aimed Shot", attributes.Physical, aim[c.TalentAttack()]
	onAim := func(h *flat.Hit) {
		if h.Element == attributes.Hydro || h.Element == attributes.Physical && c.StatusIsActive(melee) {
			apply(h)
		}
	}
	errAim := errors.New("aim called when not in ranged stance")
	c.Aim = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(melee) {
			s.Fail(errAim)
			return flat.Anim{}
		}
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		m := aimedHitmarks[hold]
		ai := &aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(ai, m, m+travelOf(p), onFlash, onAim, onSlash)
		return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
	}

	// dash and walk
	usual := c.Dash
	c.Dash = func(p flat.Params) flat.Anim {
		usual(p)
		return flat.AbilAnim(dashFrames, dashFrames[action.ActionSkill], action.DashState)
	}
	c.Walk = func(p flat.Params) flat.Anim {
		f, ok := p["f"]
		if !ok {
			f = 1
		}
		return flat.Anim{
			Fn:     func(next action.Action) int { return max(walkFrames[next], f) },
			Length: max(walkFrames[action.ActionSkill], f), CanQueue: f, State: action.WalkState,
		}
	}

	// skill
	sheathe := func(delay int) {
		t := s.F - st.cast
		cd := 45 * 60
		switch {
		case t < 2*60:
			cd = 7 * 60
		case t < 4*60:
			cd = 8 * 60
		case t < 5*60:
			cd = 9 * 60
		case t < 8*60:
			cd = 5*60 + t
		case t < 30*60:
			cd = 6*60 + t
		}
		if cons >= 1 {
			cd = int(float64(cd) * 0.8)
		}
		if st.reset {
			c.ResetCD(action.ActionSkill)
			st.reset = false
		} else {
			c.SetCDWithDelay(action.ActionSkill, cd, delay)
		}
		c.DeleteStatus(melee)
		c.N0Xingqiu = 9
	}
	timeUp := flat.Fn(func(cast int) {
		if cast == st.cast && c.StatusIsActive(melee) {
			sheathe(0)
			c.NormalCounter = 0
		}
	})
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Foul Legacy: Raging Tide",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   51.75,
		Element:    attributes.Hydro,
		Durability: 50,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	// after a stand, a walk and a dash
	take := [3][]int{skillRangedFrames, skillRangedWalkFrames, skillRangedDashFrames}
	leave := [3][]int{skillMeleeFrames, skillMeleeWalkFrames, skillMeleeDashFrames}
	var takeLeast, leaveLeast [3]int
	for i := range take {
		takeLeast[i], leaveLeast[i] = slices.Min(take[i]), slices.Min(leave[i])
	}
	hitmarks := [3]int{skillHitmark, skillWalkHitmark, skillDashHitmark}
	c.Skill = func(flat.Params) flat.Anim {
		from, delay := 0, 1
		switch s.State() {
		case action.WalkState:
			from, delay = 1, 0
		case action.DashState:
			from, delay = 2, 0
		}
		if c.StatusIsActive(melee) {
			sheathe(11 * delay)
			c.NormalCounter = 0
			return flat.AbilAnim(leave[from], leaveLeast[from], action.SkillState)
		}
		st.cast = s.F
		c.AddStatus(melee, 30*60, true)
		s.QueueAttack(&aiSkill, hitmarks[from], hitmarks[from])
		c.QueueTask(timeUp, s.F, 30*60)
		c.SetCDWithDelay(action.ActionSkill, 60, 14*delay)
		return flat.AbilAnim(take[from], takeLeast[from], action.SkillState)
	}

	// burst
	aiRanged := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Ranged Stance: Flash of Havoc",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Hydro,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6)),
	}
	aiMelee := aiRanged
	aiMelee.Abil, aiMelee.StrikeType = "Melee Stance: Light of Obliteration", attacks.StrikeTypeSlash
	aiMelee.Mult = meleeBurst[c.TalentBurst()]
	aiMelee.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 8))
	refund := flat.Fn(func(int) { c.AddEnergy(20) })
	c.Burst = func(flat.Params) flat.Anim {
		if c.StatusIsActive(melee) {
			st.reset = st.reset || cons >= 6
			s.QueueAttack(&aiMelee, burstMeleeHitmark, burstMeleeHitmark, onBlast)
			c.ConsumeEnergy(71)
			c.SetCDWithDelay(action.ActionBurst, 900, 66)
			return flat.AbilAnim(burstMeleeFrames, burstMeleeFrames[action.ActionSwap], action.BurstState)
		}
		s.After(refund, 0, 4)
		s.QueueAttack(&aiRanged, burstRangedHitmark, burstRangedHitmark, apply)
		c.ConsumeEnergy(3)
		c.SetCD(action.ActionBurst, 900)
		return flat.AbilAnim(burstRangedFrames, burstRangedFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(int, int) {
			if c.StatusIsActive(melee) {
				c.ResetCD(action.ActionSkill)
				sheathe(0)
			}
		})
		if cons >= 2 {
			// the burst of a riptide comes when the fight is over
			s.OnKill(func(*flat.Hit) {
				if s.EnemyStatusIsActive(riptide) {
					c.AddEnergy(4)
				}
			})
		}
	}
}
