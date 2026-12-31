package flat

import (
	"math/bits"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// Key is the name of a status or a buff. Sim.Key gives the number while the team is built.
type Key uint8

const maxKeys = 192

// expiry of a status or a buff. gcsim calls it active while exp+ext >= frame, but counts its value
// only while exp+ext > frame; both rules are kept.
type expiry struct{ exp, ext int32 }

func (e expiry) end() int32 { return e.exp + e.ext }

// 0 is one that was never there: at frame 0 it must not look active.
func (e expiry) active(f int) bool { x := e.end(); return x >= int32(f) && x != 0 || x <= -1 }

func (e expiry) counts(f int) bool { x := e.end(); return x > int32(f) || x == -1 }

func (e *expiry) extend(n int) { e.ext = max(e.ext+int32(n), 0) }

func until(f, dur int) expiry {
	if dur < 0 {
		return expiry{exp: -1}
	}
	return expiry{exp: int32(f + dur)}
}

type statuses struct {
	st     [maxKeys]expiry
	hitlag [maxKeys / 64]uint64 // those that hitlag extends
}

func (s *statuses) add(k Key, e expiry, hitlag bool) {
	s.st[k] = e
	if hitlag {
		s.hitlag[k>>6] |= 1 << (k & 63)
	} else {
		s.hitlag[k>>6] &^= 1 << (k & 63)
	}
}

func (s *statuses) extend(f, n int) {
	for i, w := range s.hitlag {
		for ; w != 0; w &= w - 1 {
			if e := &s.st[i<<6|bits.TrailingZeros64(w)]; e.end() > int32(f) {
				e.extend(n)
			}
		}
	}
}

// mod is a buff of one kind; val says what it gives.
type mod[T any] struct {
	expiry
	key    Key
	hitlag bool
	val    T
}

type mods[T any] struct{ m []mod[T] }

func (l *mods[T]) expiry(k Key) expiry {
	if i := l.find(k); i >= 0 {
		return l.m[i].expiry
	}
	return expiry{}
}

func (l *mods[T]) find(k Key) int {
	for i := range l.m {
		if l.m[i].key == k {
			return i
		}
	}
	return -1
}

func (l *mods[T]) add(m mod[T]) {
	if m.key == 0 {
		panic("flat: a buff without a name")
	}
	if i := l.find(m.key); i >= 0 {
		l.m[i] = m
		return
	}
	l.m = append(l.m, m)
}

func (l *mods[T]) del(k Key) {
	if i := l.find(k); i >= 0 {
		l.m = append(l.m[:i], l.m[i+1:]...)
	}
}

func (l *mods[T]) active(k Key, f int) bool {
	i := l.find(k)
	return i >= 0 && l.m[i].active(f)
}

func (l *mods[T]) drop(f int) {
	n := 0
	for i := range l.m {
		if l.m[i].counts(f) {
			if n != i {
				l.m[n] = l.m[i]
			}
			n++
		}
	}
	l.m = l.m[:n]
}

func (l *mods[T]) extend(f, n int) {
	for i := range l.m {
		if m := &l.m[i]; m.hitlag && m.end() > int32(f) {
			m.extend(n)
		}
	}
}

type (
	// StatMod gives Val, or what Fn says, to one stat.
	StatMod struct {
		Key    Key
		Dur    int // -1 for ever
		Hitlag bool
		Stat   attributes.Stat
		Extra  bool
		Val    float64
		Fn     func() float64
	}
	statVal struct {
		stat  attributes.Stat
		extra bool
		val   float64
		fn    func() float64
	}
	attackVal func(h *Hit)        // changes the stats of the hit
	reactVal  func(*Info) float64 // reaction bonus
	cdVal     func(action.Action) float64
	numVal    func() float64
	resVal    struct {
		ele attributes.Element
		val float64
	}
)

func (v *statVal) get() float64 {
	if v.fn != nil {
		return v.fn()
	}
	return v.val
}

func (c *Char) AddStatus(k Key, dur int, hitlag bool) { c.status.add(k, until(c.S.F, dur), hitlag) }
func (c *Char) StatusIsActive(k Key) bool             { return c.status.st[k].active(c.S.F) }
func (c *Char) DeleteStatus(k Key)                    { c.status.st[k] = expiry{} }
func (c *Char) StatusExpiry(k Key) int                { return int(c.status.st[k].end()) }
func (c *Char) StatusDuration(k Key) int              { return max(int(c.status.st[k].end())-c.S.F, 0) }

// ModDuration is StatusDuration of gcsim, where buffs live in the same list as statuses.
func (c *Char) ModDuration(k Key) int {
	for _, e := range [...]expiry{c.stats.expiry(k), c.attack.expiry(k), c.react.expiry(k), c.status.st[k]} {
		if x := e.end(); x > int32(c.S.F) { // as in gcsim, 0 for one without an end
			return int(x) - c.S.F
		}
	}
	return 0
}

func (c *Char) ExtendStatus(k Key, n int) {
	if e := &c.status.st[k]; e.active(c.S.F) {
		e.extend(n)
	}
}

func (c *Char) AddStatMod(m StatMod) {
	c.stats.add(mod[statVal]{until(c.S.F, m.Dur), m.Key, m.Hitlag, statVal{m.Stat, m.Extra, m.Val, m.Fn}})
}
func (c *Char) StatModIsActive(k Key) bool { return c.stats.active(k, c.S.F) }
func (c *Char) DeleteStatMod(k Key)        { c.stats.del(k) }

func (c *Char) ExtendStatMod(k Key, n int) {
	if i := c.stats.find(k); i >= 0 && c.stats.m[i].active(c.S.F) {
		c.stats.m[i].extend(n)
	}
}

func (c *Char) AddAttackMod(k Key, dur int, hitlag bool, fn func(h *Hit)) {
	c.attack.add(mod[attackVal]{until(c.S.F, dur), k, hitlag, fn})
}
func (c *Char) ExtendAttackMod(k Key, n int) {
	if i := c.attack.find(k); i >= 0 && c.attack.m[i].active(c.S.F) {
		c.attack.m[i].extend(n)
	}
}
func (c *Char) DeleteAttackMod(k Key) { c.attack.del(k) }

func (c *Char) AddReactBonusMod(k Key, dur int, hitlag bool, fn func(*Info) float64) {
	c.react.add(mod[reactVal]{until(c.S.F, dur), k, hitlag, fn})
}

func (c *Char) ExtendReactBonusMod(k Key, n int) {
	if i := c.react.find(k); i >= 0 && c.react.m[i].active(c.S.F) {
		c.react.m[i].extend(n)
	}
}

func (c *Char) AttackModIsActive(k Key) bool     { return c.attack.active(k, c.S.F) }
func (c *Char) ReactBonusModIsActive(k Key) bool { return c.react.active(k, c.S.F) }
func (c *Char) DeleteReactBonusMod(k Key)        { c.react.del(k) }

func (c *Char) AddCooldownMod(k Key, dur int, hitlag bool, fn func(action.Action) float64) {
	c.cdmod.add(mod[cdVal]{until(c.S.F, dur), k, hitlag, fn})
}

func (c *Char) AddHealBonusMod(k Key, dur int, hitlag bool, fn func() float64) {
	c.healmod.add(mod[numVal]{until(c.S.F, dur), k, hitlag, fn})
}

// snapshot adds up all stats, as gcsim's Stats does.
func (c *Char) snapshot(st *attributes.Stats) {
	*st = c.BaseStats
	old := false
	for i := range c.stats.m {
		m := &c.stats.m[i]
		if !m.counts(c.S.F) {
			old = true
			continue
		}
		st[m.val.stat] += m.val.get()
	}
	if old {
		c.stats.drop(c.S.F)
	}
}

func (c *Char) Stat(k attributes.Stat) float64 {
	v := c.BaseStats[k]
	for i := range c.stats.m {
		if m := &c.stats.m[i]; m.val.stat == k && m.counts(c.S.F) {
			v += m.val.get()
		}
	}
	return v
}

func (c *Char) NonExtraStat(k attributes.Stat) float64 {
	v := c.BaseStats[k]
	for i := range c.stats.m {
		if m := &c.stats.m[i]; m.val.stat == k && !m.val.extra && m.counts(c.S.F) {
			v += m.val.get()
		}
	}
	return v
}

func (c *Char) total(base, percent, flat attributes.Stat) float64 {
	b, p, f := c.BaseStats[base], c.BaseStats[percent], c.BaseStats[flat]
	for i := range c.stats.m {
		m := &c.stats.m[i]
		if k := m.val.stat; k != base && k != percent && k != flat || !m.counts(c.S.F) {
			continue
		}
		v := m.val.get()
		switch m.val.stat {
		case percent:
			p += v
		case flat:
			f += v
		default:
			b += v
		}
	}
	return b*(1+p) + f
}

func (c *Char) MaxHP() float64 {
	return c.total(attributes.BaseHP, attributes.HPP, attributes.HP)
}

func (c *Char) TotalAtk() float64 {
	return c.total(attributes.BaseATK, attributes.ATKP, attributes.ATK)
}

// NonExtraAtk is TotalAtk without the buffs that other buffs may not count.
func (c *Char) NonExtraAtk() float64 {
	return c.NonExtraStat(attributes.BaseATK)*(1+c.NonExtraStat(attributes.ATKP)) + c.NonExtraStat(attributes.ATK)
}

func (c *Char) TotalDef() float64 {
	return c.total(attributes.BaseDEF, attributes.DEFP, attributes.DEF)
}

func (c *Char) ReactBonus(ai *Info) float64 {
	old, v := false, 0.0
	for i := range c.react.m {
		if m := &c.react.m[i]; m.counts(c.S.F) {
			v += m.val(ai)
		} else {
			old = true
		}
	}
	if old {
		c.react.drop(c.S.F)
	}
	return v
}

func (c *Char) applyAttackMods(h *Hit) {
	if h.AttackTag.IsReaction() && !h.AttackTag.IsDirect() {
		return
	}
	old := false
	for i := range c.attack.m {
		if m := &c.attack.m[i]; m.counts(c.S.F) {
			m.val(h)
		} else {
			old = true
		}
	}
	if old {
		c.attack.drop(c.S.F)
	}
}

// StatMods is a buff of several stats. Only the first of them is found by the name.
func (s *Sim) StatMods(name string, dur int, hitlag bool, stats []attributes.Stat, val func(i int) float64) (give func(c *Char)) {
	var ms []StatMod
	for i, x := range stats {
		k := name
		if i > 0 {
			k += "#" + x.String()
		}
		ms = append(ms, StatMod{Key: s.Key(k), Dur: dur, Hitlag: hitlag, Stat: x, Val: val(i)})
	}
	return func(c *Char) {
		for _, m := range ms {
			c.AddStatMod(m)
		}
	}
}

// StatModsFn is StatMods whose values are asked for each time.
func (s *Sim) StatModsFn(name string, dur int, hitlag bool, stats []attributes.Stat, val func(i int) float64) (give func(c *Char)) {
	var ms []StatMod
	for i, x := range stats {
		k := name
		if i > 0 {
			k += "#" + x.String()
		}
		ms = append(ms, StatMod{Key: s.Key(k), Dur: dur, Hitlag: hitlag, Stat: x, Fn: func() float64 { return val(i) }})
	}
	return func(c *Char) {
		for _, m := range ms {
			c.AddStatMod(m)
		}
	}
}
