package flat

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	fieldLife  = 6 * 60
	fieldThink = 4 * 60
	maxStellar = 12
	vortexLife = 181
	maxVortex  = 6
)

// buffs of a polestar field, by stacks
var fieldBuff = [...]float64{0.2, 0.29, 0.3, 0.31, 0.32, 0.33, 0.34, 0.35, 0.36, 0.37, 0.38, 0.39, 0.4}

// contribMult is what the contributions to one stellar reaction count for, the strongest first.
var contribMult = [maxChars]float64{0.6, 0.3, 0.05, 0.05}

var vortexMult = [...]float64{0, 2, 2, 3, 3, 3, 3}

type (
	stellarKeys struct{ field, fieldICD, cryo, electro, shred, radiance, init, thrown Key }

	// stellarRules are what characters change about the reactions for the whole fight.
	stellarRules struct {
		carried    bool    // no reaction makes a polestar field
		mult       float64 // added to the multiplier of stellar swirls
		initStacks int     // of a new vortex, once in a while
		fieldStack int     // more stacks for every buff of the field
	}

	// stellar is what superconduct and cryo swirl leave behind once a character has made them stellar.
	stellar struct {
		fieldBorn, fieldEnd int // frames of the gadget; no field if the end is 0
		fieldSeq            int32
		records             bool
		record, stacks      int

		vortexSrc     int // 0 = none
		vortexStacks  int
		owner         int
		contributions int // bits of characters
		longer        int // frames more for the status after a stellar swirl
	}
)

// StellarReactions makes superconduct and cryo swirl of this team stellar.
func (s *Sim) StellarReactions(conduct, swirl bool) {
	s.conduct = s.conduct || conduct
	s.stellarSwirl = s.stellarSwirl || swirl
}

// StellarBonus makes stellar swirls stronger by mult, starts a vortex with at least init stacks
// and gives a polestar field more stacks.
func (s *Sim) StellarBonus(mult float64, init, field int) {
	s.rules.mult, s.rules.initStacks, s.rules.fieldStack = mult, init, field
}

// StellarSwirls tells whether cryo swirl is stellar; only when everybody is ready, see OnReady.
func (s *Sim) StellarSwirls() bool { return s.stellarSwirl }

// CarriesField says that a character brings the polestar field, see SetField: reactions make none.
func (s *Sim) CarriesField() { s.rules.carried = true }

// LongerRadiance adds frames to the status that a stellar swirl leaves.
func (s *Sim) LongerRadiance(frames int) { s.stellar.longer = frames }

// PolestarField is the status of everybody inside a field.
func (s *Sim) PolestarField() Key { return s.stK.field }

// RadianceSwirl is the status of everybody after a stellar swirl.
func (s *Sim) RadianceSwirl() Key { return s.stK.radiance }

// OnContribution runs once for every character of a stellar swirl, Lunar-Charged or Lunar-Crystallize: look at the tag.
func (s *Sim) OnContribution(f func(h *Hit)) { s.on.contrib = append(s.on.contrib, f) }

// OnStellarContribution is OnContribution for the stellar swirl alone.
func (s *Sim) OnStellarContribution(f func(h *Hit)) {
	s.OnContribution(func(h *Hit) {
		if h.AttackTag.IsStellarReact() {
			f(h)
		}
	})
}

// OnVortex runs when a stellar vortex appears.
func (s *Sim) OnVortex(f func()) { s.on.vortex = append(s.on.vortex, f) }

// OnDetonate runs right after a stellar vortex has exploded.
func (s *Sim) OnDetonate(f func()) { s.on.detonate = append(s.on.detonate, f) }

// HasVortex tells whether there is one on the field.
func (s *Sim) HasVortex() bool { return s.stellar.vortexSrc != 0 }

func (s *Sim) stellarInit() {
	s.stK = stellarKeys{
		s.Key(reactable.PolestarFieldKey), s.Key(reactable.PolestarFieldKey + "-icd"), s.Key(reactable.PolestarFieldKey + "-cryo"),
		s.Key(reactable.PolestarFieldKey + "-electro"), s.Key(reactable.StellarConductShredKey), s.Key(reactable.RadianceSwirlKey),
		s.Key(reactable.StellarSwirlInitStacksKey + "-cd"), s.Key(player.StellarSwirlAirborneBuff),
	}
	s.fnField, s.fnVortex, s.fnStellar = s.thinkField, s.vortexOver, s.stellarHit
}

// lastGadgetTick is the frame of the last time gadgets ticked, or would have.
func (s *Sim) lastGadgetTick() int {
	if s.ticked == s.F {
		return s.F
	}
	return s.F - 1
}

func (s *Sim) stellarConduct() {
	if !s.rules.carried {
		s.SetField(fieldLife)
	}
}

// SetField makes the polestar field last dur frames from now, whether there was one or not.
func (s *Sim) SetField(dur int) {
	st := &s.stellar
	last := s.lastGadgetTick()
	if s.gq.cur != 0 && s.gq.cur < st.fieldSeq { // an older gadget ticks, the turn of the field is to come
		last = s.F - 1
	}
	if st.fieldEnd > last {
		st.fieldEnd = last + dur
		return
	}
	last = s.lastGadgetTick()
	st.fieldBorn, st.fieldEnd, st.fieldSeq = last, last+dur, s.newGadget()
	st.records = true
	s.fieldBuffs()
	s.gq.addAs(st.fieldSeq, last, s.fnField, last, fieldThink)
}

func (s *Sim) thinkField(born int) {
	st := &s.stellar
	if st.fieldBorn != born || st.fieldEnd < s.F {
		return
	}
	s.fieldBuffs()
	s.gq.addAs(st.fieldSeq, s.F, s.fnField, born, fieldThink)
}

func (s *Sim) fieldBuffs() {
	st, k := &s.stellar, &s.stK
	st.stacks, st.record = min(st.record+s.rules.fieldStack, maxStellar), 0
	const dur = fieldThink + 1
	s.AddResistMod(k.shred, dur, attributes.Physical, -0.40)
	for i, c := range s.Chars {
		c.AddStatMod(StatMod{Key: k.cryo, Dur: dur, Hitlag: true, Stat: attributes.CryoP, Fn: s.fieldFn[i]})
		c.AddStatMod(StatMod{Key: k.electro, Dur: dur, Hitlag: true, Stat: attributes.ElectroP, Fn: s.fieldFn[i]})
		c.AddStatus(k.field, dur, true)
	}
}

// applied is a hit with an element that is about to react.
func (s *Sim) applied(h *Hit) {
	st := &s.stellar
	if h.Element != attributes.Electro && h.Element != attributes.Cryo || h.Durability <= zero {
		return
	}
	c := s.Chars[h.ActorIndex]
	if c.StatusIsActive(s.stK.fieldICD) {
		return
	}
	c.AddStatus(s.stK.fieldICD, 6, true)
	st.record = min(st.record+1, maxStellar)
}

// ExtendStatusTo makes a status last at least dur frames from now.
func (c *Char) ExtendStatusTo(k Key, dur int) {
	if e := c.status.st[k]; e.end() != -1 && int(e.end())-c.S.F < dur {
		c.AddStatus(k, dur, false)
	}
}

func (s *Sim) tryStellarSwirl(h *Hit, m aura) bool {
	e, st := &s.enemy, &s.stellar
	if h.Durability < zero || e.max(m) < zero {
		return false
	}
	h.Reacted = true
	s.emit(StellarSwirl, h)

	for _, c := range s.Chars {
		c.ExtendStatusTo(s.stK.radiance, 8*60+st.longer)
	}
	who := 1 << h.ActorIndex
	for i, d := range e.dur[m] {
		if d > zero {
			who |= 1 << i
		}
	}
	s.After(s.fnStellar, h.ActorIndex|who<<4, 3)
	st.contributions |= who
	st.owner = h.ActorIndex
	st.vortexStacks = min(st.vortexStacks+1, maxVortex)
	if st.vortexSrc == 0 {
		last := s.lastGadgetTick()
		st.vortexSrc = last + 1
		if n := s.rules.initStacks; n > 0 && s.StatusDuration(s.stK.init) == 0 {
			s.StatusAdd(s.stK.init, 60)
			st.vortexStacks = max(st.vortexStacks, n)
		}
		s.gq.addAs(s.newGadget(), last, s.fnVortex, last+1, vortexLife)
		for _, f := range s.on.vortex {
			f()
		}
	}
	if st.vortexStacks >= maxVortex {
		s.detonate()
	}
	h.Durability -= e.reduce(h.Durability, 0.5, m)
	return true
}

func (s *Sim) vortexOver(src int) {
	if s.stellar.vortexSrc == src {
		s.detonate()
	}
}

func (s *Sim) stellarHit(arg int) {
	s.contribute(arg>>4, Info{
		ActorIndex:       arg & 15,
		Abil:             "Stellar Swirl",
		Mult:             0.75 * (1 + s.rules.mult),
		AttackTag:        attacks.AttackTagReactionStellarSwirl,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Anemo,
		IgnoreDefPercent: 1,
	})
}

func (s *Sim) detonate() {
	st := &s.stellar
	who := st.contributions
	n := st.vortexStacks
	st.contributions, st.vortexSrc = 0, 0
	s.contribute(who, Info{
		ActorIndex:       st.owner,
		Abil:             "Stellar Swirl Detonation",
		Mult:             vortexMult[n] * (1 + s.rules.mult),
		AttackTag:        attacks.AttackTagReactionStellarSwirl,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Cryo,
		Durability:       25,
		IgnoreDefPercent: 1,
	})
	st.vortexStacks = 0
	s.StatusAdd(s.stK.thrown, 5*60)
	if s.animState == action.JumpState { // the template of every character looks, the first to throw stops the rest
		for i := range s.Chars {
			if s.airborne != player.Grounded {
				break
			}
			s.jumpMod |= 1 << i
			if s.F-s.StateStart() <= 10 {
				s.airborne = player.AirborneStellarSwirl
			}
		}
	}
	for _, f := range s.on.detonate {
		f()
	}
}

// contribute is QueueSpecialReactionAttack without delays.
func (s *Sim) contribute(who int, ai Info, cb ...CB) {
	var stats [maxChars]attributes.Stats
	s.snapshots(who, &ai, &stats)
	s.contributeWithSnap(who, ai, &stats, cb...)
}

func (s *Sim) snapshots(who int, ai *Info, stats *[maxChars]attributes.Stats) {
	for i, c := range s.Chars {
		if who>>i&1 != 0 {
			a := *ai
			a.ActorIndex = i
			c.Snapshot(&a, &stats[i])
		}
	}
}

func (s *Sim) contributeWithSnap(who int, ai Info, stats *[maxChars]attributes.Stats, cb ...CB) {
	type part struct {
		dmg  float64
		crit bool
	}
	var parts [maxChars]part
	n := 0
	h := s.newHit(&ai, nil)
	for i, c := range s.Chars {
		if who>>i&1 == 0 {
			continue
		}
		h.Info, h.Stats, h.Lvl = ai, stats[i], c.Base.Level
		h.ActorIndex = i
		for _, f := range s.on.contrib {
			f(h)
		}
		x := info.AttackInfo{AttackTag: h.AttackTag, BaseDmgBonus: h.BaseDmgBonus, FlatDmg: h.FlatDmg, Elevation: h.Elevation}
		p := part{dmg: combat.CalcSpecialReactionDmg(c.Base.Level, c.ReactBonus(&h.Info), x, h.Stats[attributes.EM]) * ai.Mult}
		if s.Rand.Float64() <= h.Stats[attributes.CR] {
			p.dmg *= 1 + h.Stats[attributes.CD]
			p.crit = true
		}
		if s.tape != nil {
			s.tape.add(h, c, ai.Mult, p.dmg)
		}
		k := n
		for ; k > 0 && parts[k-1].dmg < p.dmg; k-- {
			parts[k] = parts[k-1]
		}
		parts[k] = p
		n++
	}
	s.drop(h)
	if n == 0 {
		return
	}
	if s.tape != nil {
		s.tape.special()
	}
	for i, m := range contribMult {
		if i < n {
			ai.FlatDmg += parts[i].dmg * m
		}
	}
	h = s.newHit(&ai, cb)
	h.Stats, h.Lvl = attributes.Stats{}, 0
	if parts[0].crit {
		h.Stats[attributes.CR] = 1
	}
	s.apply(h)
}

// calcDirect is the damage of a talent that counts as a stellar or a lunar reaction.
func (s *Sim) calcDirect(h *Hit, group float64) (float64, bool) {
	st := &h.Stats
	dmg := h.Mult * h.base() * (1 + h.BaseDmgBonus)
	switch h.AttackTag {
	case attacks.AttackTagDirectStellarConduct:
		dmg *= reactable.StellarconductMult[s.stellar.stacks]
	case attacks.AttackTagDirectStellarSwirl:
		dmg *= 1 + s.rules.mult
	case attacks.AttackTagDirectLunarCharged:
		dmg *= 3
	case attacks.AttackTagDirectLunarCrystallize:
		dmg *= 1.6
	}
	em := st[attributes.EM]
	dmg *= 1 + (6*em)/(2000+em) + s.Chars[h.ActorIndex].ReactBonus(&h.Info)
	dmg += h.FlatDmg
	dmg *= s.defMult(h)
	dmg *= s.resMult(h)
	dmg *= group
	dmg *= 1 + h.Elevation
	cr := &st[attributes.CR]
	*cr = min(max(*cr, 0), 1)
	if h.HitWeakPoint || s.Rand.Float64() <= *cr {
		return dmg * (1 + st[attributes.CD]), true
	}
	return dmg, false
}
