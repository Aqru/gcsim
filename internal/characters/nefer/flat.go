package nefer

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Nefer, newFlat, "1b9ed36d93f24935") }

const casts = 16 // charged attacks whose tasks may still go on

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Yelan = 10
	c.SetNumCharges(action.ActionSkill, 2)
	cons, asc := c.Cons, c.Base.Ascension
	full := s.Moonsign() >= 2
	st := flat.Keep(s, &struct {
		phantasms, danceSrc int
		veil                [c2VeilStacks]struct{ src, id int } // id 0: no stack
		veils               int                                 // given so far
		burst               float64
		acts                [casts]struct {
			over             bool
			end, danceExpiry int
			finisher         int
		}
		act int // of the next one
	}{})
	var (
		dance   = s.Key(shadowDanceKey)
		seeding = s.Key(seedStateKey)
		window  = s.Key(a4WindowKey)
		partICD = s.Key(particleICDKey)
		burstK  = s.Key(burstBonusKey)
		shred   = s.Key(c4ShredKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionCharge || k != "hold" && k != "early_cancel" {
				flat.Refuse("nefer %v[%v]", a, k)
			}
		}
	}

	// veil of falsehood
	limit, veilFor, em := veilStacks, veilDur, 100.0
	if cons >= 2 {
		limit, veilFor, em = c2VeilStacks, veilDur+c2VeilDur, c2VeilEM
	}
	veils := func() (n int) {
		for _, v := range st.veil {
			if v.id != 0 {
				n++
			}
		}
		return n
	}
	veilOver := flat.Fn(func(x int) {
		if v := &st.veil[x&7]; v.id == x>>3 {
			v.id = 0
		}
	})
	veilEM := flat.StatMod{Key: s.Key(veilEMKey), Dur: veilEMDur, Hitlag: true, Stat: attributes.EM, Val: em}
	addVeil := func() {
		at := 0
		for i := range st.veil[:limit] {
			if st.veil[i].id == 0 {
				at = i
				break
			}
			if st.veil[i].src < st.veil[at].src {
				at = i
			}
		}
		st.veils++
		st.veil[at].src, st.veil[at].id = s.F, st.veils
		c.QueueTask(veilOver, st.veils<<3|at, veilFor)
		if full && veils() >= limit {
			c.AddStatMod(veilEM)
		}
	}
	bonus := func() float64 { return 1 + veilBonus*float64(veils()) }
	absorb := func() {
		if asc < 1 || !full {
			return
		}
		for range s.TakeSeeds() {
			addVeil()
		}
	}

	canPhantasm := func() bool { return c.StatusIsActive(dance) && st.phantasms > 0 && s.Dew() > 0 }
	stam := func() float64 {
		if c.StatusIsActive(dance) {
			return chargeStamDance
		}
		return chargeStam
	}
	endDance := func() {
		c.DeleteStatus(dance)
		st.phantasms = 0
	}
	c.Fields = map[string]func() int{
		"veil":     veils,
		"phantasm": func() int { return st.phantasms },
		"shadow-dance": func() int {
			if c.StatusIsActive(dance) {
				return 1
			}
			return 0
		},
	}
	c.Stam = func(a action.Action) float64 {
		switch {
		case a != action.ActionCharge:
			return -1
		case canPhantasm():
			return 0
		}
		return stam()
	}
	c.NoStam = func(p flat.Params) bool { return p["hold"] > 0 }

	circle := func(at info.Point, r float64) *flat.Pattern {
		return s.Pattern(combat.NewCircleHitOnTarget(s.Player(), at, r))
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for i, box := range attackHitboxes[n] {
			at := info.Point{Y: attackOffsets[n][i]}
			p := circle(at, box[0])
			if len(box) == 2 {
				p = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), at, box[0], box[1]))
			}
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:       c.Index,
				Abil:             fmt.Sprintf("Normal %v", n),
				AttackTag:        attacks.AttackTagNormal,
				ICDTag:           attacks.ICDTagNormalAttack,
				StrikeType:       attacks.StrikeTypeDefault,
				Element:          attributes.Dendro,
				Durability:       25,
				HitlagFactor:     0.01,
				HitlagHaltFrames: attackHitlagHaltFrame[n] * 60,
				Mult:             attack[n][c.TalentAttack()],
				At:               p,
			})
		}
	}
	normal := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		hits := attackHitmarks[n]
		for i, h := range hits {
			c.QueueTask(normal, n<<1|i, h)
		}
		a := c.NormalAnim(attackFrames, hits[len(hits)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Charge Attack",
		AttackTag:        attacks.AttackTagExtra,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Dendro,
		Durability:       25,
		HitlagFactor:     0.01,
		HitlagHaltFrames: 0.07 * 60,
		Mult:             charge[c.TalentAttack()],
		At:               circle(info.Point{Y: 1}, 3),
	}
	release := flat.Fn(func(int) {
		absorb()
		s.QueueAttack(&aiCharge, 0, 0)
	})

	// phantasm performance: 0 and 1 are hers, then the shades, the last of them of C6
	base := 0.0
	if cons >= 1 {
		base = 0.6
	}
	var show [6]flat.Info
	var showMult [6]float64
	lunar := func(i int, name string, mult, hitlag float64, at *flat.Pattern) {
		show[i] = flat.Info{
			ActorIndex:       c.Index,
			Abil:             name,
			AttackTag:        attacks.AttackTagDirectLunarBloom,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          attributes.Dendro,
			UseEM:            true,
			IgnoreDefPercent: 1,
			HitlagFactor:     0.01,
			HitlagHaltFrames: hitlag * 60,
			At:               at,
		}
		showMult[i] = mult + base
	}
	for i, r := range phantasmNeferRadius {
		show[i] = aiCharge
		show[i].Abil = fmt.Sprintf("Phantasm Performance (Nefer %v)", i+1)
		show[i].HitlagHaltFrames = phantasmNeferHitlag[i] * 60
		show[i].At = circle(info.Point{Y: phantasmNeferOffset[i]}, r)
	}
	if cons >= 6 {
		lunar(1, "Phantasm Performance (Nefer 2)", c6SecondHit, phantasmNeferHitlag[1], show[1].At)
	}
	for i, r := range phantasmShadeRadius {
		lunar(2+i, fmt.Sprintf("Phantasm Performance (Shade %v)", i+1), shades[i][c.TalentSkill()], phantasmShadeHitlag[i], circle(phantasmShadeOffset[i], r))
	}
	lunar(5, "Phantasm Performance (Shade C6)", c6FinalMult, 0, circle(info.Point{Y: 3.15}, 4.5))
	perform := flat.Fn(func(x int) {
		i, act := x&7, x>>3
		if i == 1 && st.acts[act].over {
			return
		}
		ai, veil := &show[i], bonus()
		if ai.UseEM {
			ai.Mult = showMult[i] * veil
		} else {
			ai.Mult = phantasmAtk[i][c.TalentSkill()] * veil
			ai.FlatDmg = phantasmEM[i][c.TalentSkill()] * veil * c.Stat(attributes.EM)
		}
		s.QueueAttack(ai, 0, 0)
	})
	drink := flat.Fn(func(int) {
		s.ConsumeDew(1)
		absorb()
	})
	const (
		plain = iota
		danced
		canceled
	)
	finishers := [...][]int{plain: chargeFrames, danced: phantasmFrames, canceled: phantasmCancelFrames}
	phantasm := func(act, start int, early bool) {
		a := &st.acts[act]
		a.finisher = danced
		if early {
			a.finisher = canceled
		}
		st.phantasms--
		a.danceExpiry = c.StatusExpiry(dance)
		if a.danceExpiry < s.F+start+phantasmLength {
			c.AddStatus(dance, start+phantasmLength, true)
		}
		c.QueueTask(drink, 0, start+phantasmDewFrame)
		for i, h := range phantasmNeferHitmarks {
			c.QueueTask(perform, act<<3|i, start+h)
		}
		for i, h := range phantasmShadeHitmarks {
			c.QueueTask(perform, act<<3|2+i, start+h)
		}
		if cons >= 6 {
			c.QueueTask(perform, act<<3|5, start+c6FinalHitmark)
		}
	}
	var slither flat.Fn
	slither = func(x int) {
		act, early, at := x&15, x>>4&1 != 0, x>>5
		a := &st.acts[act]
		if a.over {
			return
		}
		mod := s.StamPercent(action.ActionCharge)
		if canPhantasm() {
			a.end = at
			phantasm(act, 0, early)
			return
		}
		if at >= a.end || s.Stam() < slitherStam*mod {
			a.end = at
			s.UseStam(min(stam()*mod, s.Stam()))
			c.QueueTask(release, 0, chargeHitmark)
			return
		}
		s.UseStam(slitherStam * mod)
		absorb()
		if c.StatusIsActive(dance) && c.StatusIsActive(window) {
			more := min(max(c.Stat(attributes.EM)-500, 0)*0.001, 0.5)
			s.GainPartialDew(1 + more)
		}
		c.QueueTask(slither, x+1<<5, 1)
	}
	// a charged attack may follow another one, whose end is told after its start
	var after [casts]func(action.Action) int
	var removed [casts]func(action.AnimationState)
	for i := range casts {
		a := &st.acts[i]
		after[i] = func(next action.Action) int { return a.end + finishers[a.finisher][next] }
		removed[i] = func(action.AnimationState) {
			a.over = true
			if a.danceExpiry > 0 && (st.phantasms == 0 || s.F >= a.danceExpiry) {
				endDance()
			}
		}
	}
	c.Charge = func(p flat.Params) flat.Anim {
		windup := chargeWindup
		if x := s.State(); x == action.NormalAttackState || x == action.BurstState {
			windup = 0
		}
		act := st.act
		st.act = (act + 1) % casts
		a := &st.acts[act]
		a.over, a.end, a.danceExpiry, a.finisher = false, 0, 0, plain
		length := chargeFrames[action.InvalidAction]
		early := p["early_cancel"] != 0
		switch {
		case canPhantasm():
			a.end = windup
			length = windup + phantasmLength
			phantasm(act, windup, early)
		case p["hold"] > 0:
			a.end = windup + min(p["hold"], slitherMaxDur)
			length = a.end + phantasmLength
			x := windup<<5 | act
			if early {
				x |= 16
			}
			c.QueueTask(slither, x, windup)
		default:
			c.QueueTask(release, 0, chargeHitmark)
		}
		return flat.Anim{
			Fn:        after[act],
			Length:    length,
			CanQueue:  min(windup+phantasmNeferHitmarks[0], chargeFrames[action.ActionSwap]),
			State:     action.ChargeAttackState,
			OnRemoved: removed[act],
		}
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Senet Strategy: Dance of a Thousand Nights",
		AttackTag:    attacks.AttackTagElementalArt,
		ICDTag:       attacks.ICDTagElementalArt,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Dendro,
		Durability:   25,
		HitlagFactor: 0.01,
		Mult:         skillAtk[c.TalentSkill()],
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 10))
	var shredding flat.Fn
	shredding = func(src int) {
		if cons < 4 || src != st.danceSrc || !c.StatusIsActive(dance) {
			return
		}
		if near {
			s.AddResistMod(shred, c4ShredDur, attributes.Dendro, -0.2)
		}
		c.QueueTask(shredding, src, c4ShredInterval)
	}
	begin := flat.Fn(func(int) {
		c.AddStatus(dance, shadowDanceDur, true)
		st.phantasms = maxPhantasms
		st.danceSrc = s.F
		shredding(s.F)
		if asc >= 1 && full {
			c.AddStatus(seeding, seedStateDur, true)
			s.PlantSeeds(seedDur)
		}
		if asc >= 1 && cons >= 2 {
			addVeil()
			addVeil()
		}
	})
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.2*60, false)
		n := 2.0
		if s.Rand.Float64() < 0.6667 {
			n = 3
		}
		s.QueueParticle(n, attributes.Dendro, c.ParticleDelay)
	}
	strike := flat.Fn(func(int) {
		aiSkill.FlatDmg = skillEM[c.TalentSkill()] * c.Stat(attributes.EM)
		s.QueueAttack(&aiSkill, 0, 0, particle)
	})
	c.Skill = func(flat.Params) flat.Anim {
		c.QueueTask(begin, 0, skillCDStart)
		c.QueueTask(strike, 0, skillHitmark)
		c.SetCDWithDelay(action.ActionSkill, 9*60, skillCDStart)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	var eyes [2]flat.Info
	for i := range eyes {
		eyes[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Sacred Vow: True Eye's Phantasm (Hit %v)", i+1),
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagNeferElementalBurst,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Dendro,
			Durability: 25,
			Mult:       burstAtk[i][c.TalentBurst()],
			At:         circle(info.Point{Y: 5}, 6.5),
		}
	}
	eye := flat.Fn(func(i int) {
		eyes[i].FlatDmg = burstEM[i][c.TalentBurst()] * c.Stat(attributes.EM)
		s.QueueAttack(&eyes[i], 0, 0)
	})
	raise := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalBurst {
			h.Stats[attributes.DmgP] += st.burst
		}
	}
	afterBurst := func(next action.Action) int {
		if next == action.ActionCharge && canPhantasm() {
			return 124
		}
		return burstFrames[next]
	}
	c.Burst = func(flat.Params) flat.Anim {
		c.DeleteAttackMod(burstK)
		if n := veils(); n > 0 {
			for i := range st.veil {
				st.veil[i].id = 0
			}
			st.burst = float64(n) * burstVeil[c.TalentBurst()]
			c.AddAttackMod(burstK, 10*60, true, raise)
		}
		for i, h := range burstHitmarks {
			c.QueueTask(eye, i, h)
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(7)
		a := flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
		a.Frames, a.Fn = nil, afterBurst
		return a
	}

	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagDirectLunarBloom {
				h.BaseDmgBonus += min(c.Stat(attributes.EM)*0.000175, 0.14)
			}
		})
		if asc >= 1 && full {
			plant := flat.Fn(func(int) { s.PlantSeeds(seedDur) })
			s.OnCore(func() {
				if c.StatusIsActive(seeding) {
					s.After(plant, 0, 1)
				}
			})
		}
		if asc >= 4 {
			s.OnReact(func(*flat.Hit) { c.AddStatus(window, a4WindowDur, true) }, flat.LunarBloom)
		}
		if cons >= 4 {
			s.OnDewGain(func() float64 {
				if c.StatusIsActive(dance) {
					return 0.25
				}
				return 0
			})
		}
		if cons >= 6 && full {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagDirectLunarBloom {
					h.Elevation += 0.15
				}
			})
		}
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				endDance()
			}
		})
	}
}
