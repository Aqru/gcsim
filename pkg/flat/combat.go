package flat

import (
	"math"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const maxCB = 6

type (
	// Info is gcsim's info.AttackInfo without what no ported part uses. At is the attack pattern,
	// made while the team is built; nil hits the enemy and nothing else.
	Info struct {
		ActorIndex       int
		Abil             string
		AttackTag        attacks.AttackTag
		ICDTag           attacks.ICDTag
		ICDGroup         attacks.ICDGroup
		StrikeType       attacks.StrikeType
		Element          attributes.Element
		Durability       float64
		Mult             float64
		FlatDmg          float64
		BaseDmgBonus     float64
		Elevation        float64
		IgnoreDefPercent float64
		HitlagHaltFrames float64
		HitlagFactor     float64
		AmpMult          float64
		PoiseDMG         float64 // blunt attacks only

		CanBeDefenseHalted   bool
		IsDeployable         bool
		HitWeakPoint         bool
		HitlagOnHeadshotOnly bool
		ExtraTag             attacks.AttackTag // gcsim's AdditionalTags, one of them
		UseHP, UseDef, UseEM bool
		IgnoreInfusion       bool
		NoImpulse            bool // of the attack, or the enemy was frozen before the hit
		SourceIsSim          bool
		Amped, Catalyzed     bool
		AmpType              info.ReactionType
		// SwirlsLures lets an anemo hit swirl what the lures carry
		SwirlsLures bool
		At          *Pattern
	}

	// CB runs when the damage of a hit is dealt.
	CB func(h *Hit)

	Hit struct {
		Info
		Stats   attributes.Stats
		Lvl     int
		From    int // the frame of the snapshot
		Reacted bool
		Crit    bool
		Dmg     float64
		cb      [maxCB]CB
		index   int32
	}
)

func (s *Sim) newHit(ai *Info, cb []CB) *Hit {
	var h *Hit
	if n := len(s.free); n > 0 {
		h = s.hits[s.free[n-1]]
		s.free = s.free[:n-1]
	} else {
		h = &Hit{index: int32(len(s.hits))}
		s.hits = append(s.hits, h)
	}
	h.Info = *ai
	h.Reacted = false
	h.cb = [maxCB]CB{}
	n := 0
	for _, f := range cb {
		if f != nil {
			h.cb[n] = f
			n++
		}
	}
	return h
}

// Then adds a callback to a hit on its way.
func (h *Hit) Then(f CB) {
	n := 0
	for h.cb[n] != nil {
		n++
	}
	h.cb[n] = f
}

// QueueAttack is gcsim's, the pattern apart.
func (s *Sim) QueueAttack(ai *Info, snapshotDelay, dmgDelay int, cb ...CB) {
	h := s.newHit(ai, cb)
	switch {
	case snapshotDelay < 0:
		h.Stats, h.Lvl = attributes.Stats{}, 0
		s.queueDmg(h, dmgDelay)
	case snapshotDelay == 0:
		s.snapshot(h)
		s.queueDmg(h, dmgDelay)
	default:
		s.After(s.fnSnap, int(h.index)|(dmgDelay-snapshotDelay)<<16, snapshotDelay)
	}
}

func (s *Sim) snapThen(arg int) {
	h := s.hits[arg&0xffff]
	s.snapshot(h)
	s.queueDmg(h, arg>>16)
}

// QueueAttackWithSnap takes the snapshot for one of this frame, see Hit.From.
func (s *Sim) QueueAttackWithSnap(ai *Info, st *attributes.Stats, lvl, dmgDelay int, cb ...CB) {
	h := s.newHit(ai, cb)
	h.Stats, h.Lvl, h.From = *st, lvl, s.F
	s.queueDmg(h, dmgDelay)
}

func (s *Sim) queueDmg(h *Hit, delay int) {
	if delay == 0 {
		s.apply(h)
		return
	}
	s.After(s.fnApply, int(h.index), delay)
}

// Snapshot fills st and may change the element of ai, as the character's Snapshot does.
func (c *Char) Snapshot(ai *Info, st *attributes.Stats) {
	c.snapshot(st)
	if i := &c.infusion; i.on && !ai.IgnoreInfusion && i.tags>>ai.AttackTag&1 != 0 && (i.expiry > float64(c.S.F) || i.expiry == -1) {
		ai.Element = i.ele
	}
	if c.Infuse != nil {
		c.Infuse(ai)
	}
	if c.InSnapshot != nil {
		c.InSnapshot(ai, st)
	}
}

func (s *Sim) snapshot(h *Hit) {
	c := s.Chars[h.ActorIndex]
	c.Snapshot(&h.Info, &h.Stats)
	h.Lvl, h.From = c.Base.Level, s.F
}

func (s *Sim) drop(h *Hit) { s.free = append(s.free, h.index) }

func (s *Sim) apply(h *Hit) {
	for _, f := range s.on.apply {
		f(h)
	}
	dur, ele := h.Durability, h.Element
	hit := (h.At == nil || !h.At.miss) && !s.enemy.dead
	if hit {
		s.handle(h)
	}
	if h.SwirlsLures {
		s.swirlLures(h)
	}
	if len(s.cores) > 0 && h.At != nil && dur >= zero {
		s.hitCores(h)
	}
	if len(s.decoys) > 0 && h.At != nil && dur > 0 {
		s.hitDecoys(h, ele, dur)
	}
	if !hit {
		s.drop(h)
		return
	}
	if !h.IsDeployable && s.cfg.Settings.EnableHitlag {
		dur = h.HitlagHaltFrames
		if h.CanBeDefenseHalted && s.cfg.Settings.DefHalt {
			dur += 3.6
		}
		if dur > 0 && h.ActorIndex == s.active {
			s.Chars[s.active].hitlag(h.HitlagFactor, dur)
		}
	}
}

// ele returns the damage bonus stat of an element
var eleStat = func() (t [16]attributes.Stat) {
	for i := range t {
		t[i] = attributes.EleToDmgP(attributes.Element(i))
	}
	return t
}()

func (s *Sim) handle(h *Hit) {
	e := &s.enemy
	group := 1.0
	if !h.SourceIsSim {
		group = e.icd.groupMult(s, &h.Info)
	}
	if group > 0 {
		for _, f := range s.on.hit {
			f(h)
		}
	}
	if !h.SourceIsSim {
		s.Chars[h.ActorIndex].applyAttackMods(h)
	}
	if e.live&(1<<auFrozen) != 0 {
		h.NoImpulse = h.NoImpulse || e.max(auFrozen) > zero
		s.shatter(h)
	}
	if h.Durability > 0 {
		if h.ICDTag != attacks.ICDTagNone {
			h.Durability *= e.icd.willApply(s, h.ICDTag, h.ICDGroup, h.ActorIndex)
			if h.ICDTag == attacks.ICDTagBurningDamage {
				for i := range s.Chars {
					if i != h.ActorIndex {
						h.Durability *= e.icd.willApply(s, h.ICDTag, h.ICDGroup, i)
					}
				}
			}
		}
		if h.Durability > 0 && h.Element != attributes.Physical {
			s.react(h)
		}
	}
	cr := h.Stats[attributes.CR]
	h.Dmg, h.Crit = s.calc(h, group)
	if s.tape != nil {
		s.tape.hit(h, cr)
	}
	if s.cfg.Settings.EnableHitlag && (!h.HitlagOnHeadshotOnly || h.HitWeakPoint) {
		dur := h.HitlagHaltFrames
		if h.CanBeDefenseHalted && s.cfg.Settings.DefHalt {
			dur += 3.6
		}
		if dur = math.Ceil(dur); dur > 0 {
			e.hitlag(s.F, h.HitlagFactor, dur)
		}
	}
	if e.dropEvery > 0 {
		if n := int(e.taken / e.dropEvery); n > e.drops {
			if num := e.drop.num * float64(n-e.drops); num > 0 {
				s.QueueParticle(num, e.drop.ele, 100)
			}
			e.drops = n
		}
	}
	s.After(s.fnLand, int(h.index), 0)
}

func (s *Sim) calc(h *Hit, group float64) (float64, bool) {
	if h.AttackTag.IsDirect() {
		return s.calcDirect(h, group)
	}
	st := &h.Stats
	bonus := 0.0
	if !h.AttackTag.IsReaction() {
		if k := eleStat[h.Element]; k != attributes.NoStat {
			bonus = st[k]
		}
		bonus += st[attributes.DmgP]
	}
	dmg := (h.Mult*h.base()*(1+h.BaseDmgBonus) + h.FlatDmg) * (1 + bonus)
	cr := &st[attributes.CR]
	if *cr < 0 {
		*cr = 0
	}
	if *cr > 1 {
		*cr = 1
	}
	dmg *= s.defMult(h)
	dmg *= s.resMult(h)
	crit := false
	if h.HitWeakPoint || s.Rand.Float64() <= *cr {
		dmg *= 1 + st[attributes.CD]
		crit = true
	}
	if h.Amped {
		em := st[attributes.EM]
		b := (2.78 * em) / (1400 + em)
		dmg *= h.AmpMult * (1 + b + s.Chars[h.ActorIndex].ReactBonus(&h.Info))
	}
	dmg *= group
	dmg *= 1 + h.Elevation
	return dmg, crit
}

// base is the stat the hit grows with.
func (h *Hit) base() float64 {
	st := &h.Stats
	switch {
	case h.UseHP:
		return st[attributes.BaseHP]*(1+st[attributes.HPP]) + st[attributes.HP]
	case h.UseDef:
		return st[attributes.BaseDEF]*(1+st[attributes.DEFP]) + st[attributes.DEF]
	case h.UseEM:
		return st[attributes.EM]
	}
	return st[attributes.BaseATK]*(1+st[attributes.ATKP]) + st[attributes.ATK]
}

func (s *Sim) defMult(h *Hit) float64 {
	e := &s.enemy
	def := min(e.defAdj(s.F), 0.9)
	return float64(h.Lvl+100) / (float64(h.Lvl+100) + float64(e.level+100)*(1+def)*(1-min(h.IgnoreDefPercent, 1.0)))
}

func (s *Sim) resMult(h *Hit) float64 {
	res := s.enemy.resist(s.F, h.Element)
	switch {
	case res >= 0 && res < 0.75:
		return 1 - res
	case res >= 0.75:
		return 1 / (4*res + 1)
	}
	return 1 - res/2
}

func (s *Sim) land(i int) {
	h := s.hits[i]
	if e := &s.enemy; e.mortal {
		dmg := min(h.Dmg, e.hp)
		e.hp -= dmg
		e.taken += dmg
		if e.hp <= 0 {
			e.dead = true
			h.Dmg = dmg
			for _, f := range s.on.killed {
				f(h)
			}
		}
	}
	if h.Durability > 0 && !h.Reacted && h.Element != attributes.Physical && !s.enemy.dead {
		s.enemy.attachOrRefill(h)
	}
	s.Total += h.Dmg
	if h.AttackTag == attacks.AttackTagSuperconductDamage {
		s.AddResistMod(s.superKey, 12*60, attributes.Physical, -0.4)
	}
	for _, f := range s.on.damage {
		f(h)
	}
	if h.AttackTag == attacks.AttackTagECDamage {
		s.enemy.ecDamage(s, h)
	}
	if s.OnHit != nil {
		s.OnHit(h)
	}
	for _, f := range h.cb {
		if f == nil {
			break
		}
		f(h)
	}
	s.drop(h)
}

type icdSlot struct {
	key           uint32
	n, dmgN       int16
	on, dmgOn     bool
	reset, dmgRst timer
}

type enemy struct {
	level     int
	base      [16]float64
	mortal    bool // the fight goes on until it is dead or the script ends
	maxHP     float64
	dropEvery float64 // it drops particles each time it has lost so much
	drop      particle
	queue     queue
	res       mods[resVal]
	def       mods[float64]
	freezeRes float64
	enemyState
	auras
}

type enemyState struct {
	hp, taken float64
	drops     int
	dead      bool
	frozen    int
	status    statuses
	Tags      [maxKeys]int32
	icd       icds
}

// icds are the counters of one target.
type icds struct {
	s [32]icdSlot
	n int
}

func (t *icds) slot(char int, tag attacks.ICDTag, grp attacks.ICDGroup) *icdSlot {
	k := uint32(char) | uint32(tag)<<4 | uint32(grp)<<16
	for i := range t.s[:t.n] {
		if t.s[i].key == k {
			return &t.s[i]
		}
	}
	s := &t.s[t.n]
	t.n++
	*s = icdSlot{key: k}
	return s
}

func seqAt(seq []float64, n int16) float64 { return seq[min(int(n), len(seq)-1)] }

func (t *icds) willApply(s *Sim, tag attacks.ICDTag, grp attacks.ICDGroup, char int) float64 {
	if tag == attacks.ICDTagNone {
		return 1
	}
	i := t.slot(char, tag, grp)
	if i.on && s.due(i.reset) {
		i.on, i.n = false, 0
	}
	if !i.on {
		i.on = true
		i.reset = s.timer(attacks.ICDGroupResetTimer[grp] - 1)
	}
	v := seqAt(attacks.ICDGroupEleApplicationSequence[grp], i.n)
	i.n++
	return v
}

func (t *icds) groupMult(s *Sim, h *Info) float64 {
	i := t.slot(h.ActorIndex, h.ICDTag, h.ICDGroup)
	if i.dmgOn && s.due(i.dmgRst) {
		i.dmgOn, i.dmgN = false, 0
	}
	if !i.dmgOn {
		i.dmgOn = true
		i.dmgRst = s.timer(attacks.ICDGroupResetTimer[h.ICDGroup] - 1)
	}
	v := seqAt(attacks.ICDGroupDamageSequence[h.ICDGroup], i.dmgN)
	i.dmgN++
	return v
}

func (e *enemy) resist(f int, ele attributes.Element) float64 {
	r := e.base[ele]
	for i := range e.res.m {
		if m := &e.res.m[i]; m.val.ele == ele && m.end() > int32(f) {
			r += m.val.val
		}
	}
	return r
}

func (e *enemy) defAdj(f int) float64 {
	r := 0.0
	for i := range e.def.m {
		if m := &e.def.m[i]; m.end() > int32(f) {
			r += m.val
		}
	}
	return r
}

func (e *enemy) hitlag(f int, factor, dur float64) {
	n := int(math.Ceil(dur * (1 - factor)))
	if n <= e.frozen {
		return
	}
	ext := n - e.frozen
	e.frozen = n
	e.status.extend(f, ext)
	e.res.extend(f, ext)
	e.def.extend(f, ext)
	e.queue.extend(ext)
}

func (s *Sim) EnemyStatus(k Key, dur int, hitlag bool) {
	s.enemy.status.add(k, until(s.F, dur), hitlag)
}
func (s *Sim) EnemyStatusIsActive(k Key) bool { return s.enemy.status.st[k].active(s.F) }
func (s *Sim) EnemyStatusExpiry(k Key) int    { return int(s.enemy.status.st[k].end()) }
func (s *Sim) EnemyDeleteStatus(k Key)        { s.enemy.status.st[k] = expiry{} }
func (s *Sim) EnemyTag(k Key) *int32          { return &s.enemy.Tags[k] }

func (s *Sim) AddResistMod(k Key, dur int, ele attributes.Element, v float64) {
	s.enemy.res.add(mod[resVal]{until(s.F, dur), k, true, resVal{ele, v}})
}

func (s *Sim) ResistModIsActive(k Key) bool { return s.enemy.res.active(k, s.F) }

// Superconducted tells whether the enemy has the physical shred of superconduct or stellar-conduct.
func (s *Sim) Superconducted() bool {
	return s.ResistModIsActive(s.superKey) || s.ResistModIsActive(s.stK.shred)
}

func (s *Sim) AddDefMod(k Key, dur int, v float64) {
	s.enemy.def.add(mod[float64]{until(s.F, dur), k, true, v})
}

func (s *Sim) QueueEnemyTask(fn Fn, arg, delay int) {
	if delay == 0 {
		fn(arg)
		return
	}
	s.enemy.queue.add(s.F, fn, arg, delay)
}

// reactionDmg is CalcReactionDmg without the character's level taken twice.
func (c *Char) reactionDmg(ai *Info, em float64) float64 {
	return (1 + ((16 * em) / (2000 + em)) + c.ReactBonus(ai)) * combat.CalcReactionBaseDmg(c.Base.Level)
}
