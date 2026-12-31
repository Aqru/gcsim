package flat

import (
	"math"

	"github.com/genshinsim/gcsim/internal/template/crystallize"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
)

var swirls = [nReact]struct {
	name info.ReactionType
	ele  attributes.Element
	gcd  aura
	tag  attacks.AttackTag
	icd  attacks.ICDTag
}{
	SwirlElectro: {info.ReactionTypeSwirlElectro, attributes.Electro, auElectro, attacks.AttackTagSwirlElectro, attacks.ICDTagSwirlElectro},
	SwirlHydro:   {info.ReactionTypeSwirlHydro, attributes.Hydro, auHydro, attacks.AttackTagSwirlHydro, attacks.ICDTagSwirlHydro},
	SwirlPyro:    {info.ReactionTypeSwirlPyro, attributes.Pyro, auPyro, attacks.AttackTagSwirlPyro, attacks.ICDTagSwirlPyro},
	SwirlCryo:    {info.ReactionTypeSwirlCryo, attributes.Cryo, auCryo, attacks.AttackTagSwirlCryo, attacks.ICDTagSwirlCryo},
}

func (s *Sim) trySwirl(h *Hit, m aura, r React) bool {
	if r == SwirlCryo && s.stellarSwirl {
		return s.tryStellarSwirl(h, m)
	}
	e := &s.enemy
	if h.Durability < zero || e.max(m) < zero {
		return false
	}
	var used float64
	if m == auPyro {
		used = e.reduce(h.Durability, 0.5, auPyro, auBurning)
	} else {
		used = e.reduce(h.Durability, 0.5, m)
	}
	dur := 1.25*(h.Durability-1) + 25
	if used < h.Durability {
		dur = 1.25*(0.5*used-1) + 25
	}
	h.spend(used)
	if m == auPyro {
		e.burningCheck()
	}
	s.emit(r, h)
	w := &swirls[r]
	if s.F >= e.swirlGCD[w.gcd] {
		e.swirlGCD[w.gcd] = s.F + 6
		ai := Info{
			ActorIndex:       h.ActorIndex,
			Abil:             string(w.name),
			AttackTag:        w.tag,
			ICDTag:           w.icd,
			ICDGroup:         attacks.ICDGroupReactionA,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          w.ele,
			IgnoreDefPercent: 1,
		}
		em := s.reactionInfo(&ai, 0.6)
		lvl := s.Chars[ai.ActorIndex].Base.Level
		s.reactionHit(&ai, em, lvl, 1)
		// the second one spreads the element: around the only enemy there are but dendro cores
		if w.ele == attributes.Hydro {
			ai.FlatDmg = 0
		}
		ai.Durability = dur
		ai.At = s.around5
		s.reactionHit(&ai, em, lvl, 5)
	}
	if m == auFrozen {
		s.checkFreeze()
	}
	return true
}

func (e *enemy) checkEC() {
	if e.max(auElectro) < zero || e.max(auHydro) < zero {
		e.ecTick = -1
		e.ecOn = false
	}
}

const (
	shardDelay  = 23
	shardPickup = 31
	shardLife   = 15 * 60
	maxShards   = 3
)

type shard struct {
	born int
	char int
	ele  attributes.Element
	em   float64
	away float64 // from the player
}

func (s *Sim) tryCrystallize(h *Hit, ele attributes.Element, r React, ms ...aura) {
	e := &s.enemy
	if h.Durability < zero || s.F < e.crystalGCD {
		return
	}
	if ms[0] != auPyro && e.max(ms[0]) <= zero {
		return
	}
	e.crystalGCD = s.F + 60
	s.After(s.fnShard, h.ActorIndex|int(ele)<<4, shardDelay)
	h.spend(e.reduce(h.Durability, 0.5, ms...))
	s.emit(r, h)
	switch {
	case ms[0] == auElectro && e.max(auHydro) > zero:
		e.checkEC()
	case ms[0] == auFrozen:
		s.checkFreeze()
	}
}

func (s *Sim) addShard(arg int) {
	c := s.Chars[arg&15]
	c.snapshot(&s.scratch) // not Stat: a snapshot also forgets the buffs that are over
	em := s.scratch[attributes.EM]
	t := s.Target().Shape().(*info.Circle)
	r := t.Radius() + 0.5
	pos := info.CalcRandomPointFromCenter(t.Pos(), r, r, s.Rand)
	s.oldShards()
	if len(s.shards) == maxShards {
		s.shards = append(s.shards[:0], s.shards[1:]...)
	}
	s.shards = append(s.shards, shard{s.F, c.Index, attributes.Element(arg >> 4), em, pos.Distance(s.Player().Pos())})
}

func (s *Sim) oldShards() {
	for len(s.shards) > 0 && s.shards[0].born+shardLife <= s.F {
		s.shards = append(s.shards[:0], s.shards[1:]...)
	}
}

// shardsReady counts the shards of the element, or all, that somebody could pick up now.
func (s *Sim) shardsReady(ele attributes.Element) int {
	s.oldShards()
	n := 0
	for i := range s.shards {
		if x := &s.shards[i]; (ele == attributes.NoElement || x.ele == ele) && s.F >= x.born+shardPickup {
			n++
		}
	}
	return n
}

// PickUp takes the oldest shard of the element, or of any, and says whether there was one.
func (s *Sim) PickUp(ele attributes.Element, anyEle bool) bool {
	s.oldShards()
	for i := range s.shards {
		x := s.shards[i]
		if !anyEle && x.ele != ele || s.F < x.born+shardPickup {
			continue
		}
		s.shards = append(s.shards[:i], s.shards[i+1:]...)
		s.shardShield(&x)
		return true
	}
	return false
}

// PickUpAll takes every shard within some meters of the player that can be picked up now.
func (s *Sim) PickUpAll(within float64) {
	s.oldShards()
	for i := 0; i < len(s.shards); {
		x := s.shards[i]
		if x.away > within || s.F < x.born+shardPickup {
			i++
			continue
		}
		s.shards = append(s.shards[:i], s.shards[i+1:]...)
		s.shardShield(&x)
	}
}

func (s *Sim) shardShield(x *shard) {
	t := crystallize.NewShield(x.char, x.ele, x.born, s.Chars[x.char].Base.Level, x.em, 0)
	s.AddShield(Shield{
		Type: shield.Crystallize, Owner: x.char, Target: -1, Ele: t.Ele, HP: t.HP, Expires: s.F + 906,
		Bonus: (40.0 / 9.0) * (x.em / (1400 + x.em)),
	})
}

// PullShard draws in the oldest shard within some meters that can be picked up when it arrives.
func (s *Sim) PullShard(within float64) {
	s.oldShards()
	for i := range s.shards {
		x := &s.shards[i]
		at := s.F + int(math.Ceil(x.away/0.4))
		if x.away > within || at < x.born+shardPickup {
			continue
		}
		s.pulled = append(s.pulled, *x)
		s.After(s.fnPull, len(s.pulled)-1, at-s.F)
		return
	}
}

// PullShards draws in the shards within 12m that arrive before the frame, 0.4m per frame.
func (s *Sim) PullShards(before int) {
	s.oldShards()
	for i := range s.shards {
		x := &s.shards[i]
		at := s.F + int(math.Ceil(x.away/0.4))
		if x.away > 12 || at >= before || at < x.born+shardPickup {
			continue
		}
		s.pulled = append(s.pulled, *x)
		s.After(s.fnPull, len(s.pulled)-1, at-s.F)
	}
}

// pullIn gives the shield even if somebody else took the shard on its way, as gcsim does.
func (s *Sim) pullIn(i int) {
	x := s.pulled[i]
	for j := range s.shards {
		if s.shards[j].born == x.born {
			s.shards = append(s.shards[:j], s.shards[j+1:]...)
			break
		}
	}
	s.shardShield(&x)
}

// Shield is gcsim's shield template.
type Shield struct {
	Type    shield.Type
	Owner   int
	Target  int // -1 for whoever is active
	Ele     attributes.Element
	HP      float64
	Expires int
	Bonus   float64 // of its own strength
	Over    Fn      // when it expires or another takes its place
	Arg     int
	Damaged func(dmg float64, holds bool)
}

func (s *Sim) OnShielded(f func(*Shield))    { s.on.shielded = append(s.on.shielded, f) }
func (s *Sim) OnShieldBreak(f func(*Shield)) { s.on.broken = append(s.on.broken, f) }

func (s *Sim) AddShield(x Shield) {
	at := -1
	for i := range s.shields {
		if y := &s.shields[i]; y.Type == x.Type && y.Target == x.Target {
			at = i
		}
	}
	if at >= 0 {
		if y := &s.shields[at]; y.Over != nil {
			y.Over(y.Arg)
		}
		s.shields[at] = x
	} else {
		s.shields = append(s.shields, x)
	}
	for _, f := range s.on.shielded {
		f(&x)
	}
}

// ShieldOf returns the shield of the type, or nil. It is good until the next change.
func (s *Sim) ShieldOf(t shield.Type) *Shield {
	for i := range s.shields {
		if s.shields[i].Type == t {
			return &s.shields[i]
		}
	}
	return nil
}

// IsShielded tells whether the character stands behind a shield.
func (s *Sim) IsShielded(char int) bool {
	for i := range s.shields {
		if t := s.shields[i].Target; t == -1 && char == s.active || t == char {
			return true
		}
	}
	return false
}

func (s *Sim) expireShields() {
	for i := range s.shields {
		if s.shields[i].Expires == s.F {
			s.dropShields(func(x *Shield) bool {
				if x.Expires != s.F {
					return true
				}
				if x.Over != nil {
					x.Over(x.Arg)
				}
				return false
			})
			return
		}
	}
}

func (s *Sim) dropShields(stays func(*Shield) bool) {
	var gone [8]Shield
	k, n := 0, 0
	for i := range s.shields {
		x := s.shields[i]
		if stays(&x) {
			s.shields[n] = x
			n++
		} else {
			gone[k] = x
			k++
		}
	}
	s.shields = s.shields[:n]
	for i := range gone[:k] {
		for _, f := range s.on.broken {
			f(&gone[i])
		}
	}
}

func (s *Sim) AddShieldBonusMod(k Key, dur int, f func() float64) {
	s.shieldMods.add(mod[numVal]{until(s.F, dur), k, false, f})
}

func (s *Sim) ShieldBonus() float64 {
	v := 0.0
	for i := range s.shieldMods.m {
		if m := &s.shieldMods.m[i]; m.counts(s.F) {
			v += m.val()
		}
	}
	return v
}

// shieldDamage returns what the shields of the character let through.
func (s *Sim) shieldDamage(char int, dmg float64, ele attributes.Element) float64 {
	if len(s.shields) == 0 {
		return dmg
	}
	bonus := s.ShieldBonus()
	least := dmg
	s.dropShields(func(x *Shield) bool {
		if x.Target == -1 && char != s.active || x.Target != -1 && x.Target != char {
			return true
		}
		same := 1.0
		if ele == x.Ele {
			same = 2.5
		}
		if ele == attributes.Geo {
			same = 1.5
		}
		b := bonus
		b += x.Bonus
		block := x.HP * same * (1 + b)
		x.HP -= x.HP * (dmg / block)
		if x.HP < 0 {
			x.HP = 0
		}
		least = min(least, max(dmg-block, 0))
		if x.Damaged != nil {
			x.Damaged(dmg, x.HP != 0)
		}
		return x.HP != 0
	})
	return least
}

// resonances

func (s *Sim) cryoResonance() {
	k := s.Key("cryo-res")
	for _, c := range s.Chars {
		c.AddAttackMod(k, -1, false, func(h *Hit) {
			if s.AuraContains(attributes.Cryo) {
				h.Stats[attributes.CR] += .15
			}
		})
	}
	s.OnContribution(func(h *Hit) {
		if s.AuraContains(attributes.Cryo) {
			h.Stats[attributes.CR] += .15
		}
	})
}

func (s *Sim) anemoResonance() {
	s.AddStamPercentMod(func(action.Action) float64 { return -0.15 })
	k := s.Key("anemo-res-cd")
	for _, c := range s.Chars {
		c.AddCooldownMod(k, -1, false, func(action.Action) float64 { return -0.05 })
	}
}

func (s *Sim) geoResonance() {
	k := s.Key("geo-res")
	s.AddShieldBonusMod(k, -1, func() float64 { return 0.15 })
	s.OnEnemyDamage(func(h *Hit) {
		if s.geoOn && s.active == h.ActorIndex {
			s.AddResistMod(k, 15*60, attributes.Geo, -0.2)
		}
	})
	for _, c := range s.Chars {
		c.AddAttackMod(k, -1, false, func(h *Hit) {
			if s.geoOn && s.active == c.Index {
				h.Stats[attributes.DmgP] += .15
			}
		})
	}
	again := func() {
		s.geoSrc = s.F
		s.geoTick(s.F)
	}
	s.OnSwap(func(int, int) { again() })
	s.OnShielded(func(*Shield) { again() })
	s.OnShieldBreak(func(*Shield) { again() })
}

func (s *Sim) geoTick(src int) {
	if s.geoSrc != src {
		return
	}
	s.geoOn = s.IsShielded(s.active) || s.Moondrifts() > 0
	s.ActiveChar().QueueTask(s.fnGeo, src, 60)
}

func (s *Sim) dendroResonance() {
	k50, k30, k20 := s.Key("dendro-res-50"), s.Key("dendro-res-30"), s.Key("dendro-res-20")
	for _, c := range s.Chars {
		c.AddStatMod(StatMod{Key: k50, Dur: -1, Stat: attributes.EM, Val: 50})
	}
	all := func(k Key, v float64) func(*Hit) {
		return func(*Hit) {
			for _, c := range s.Chars {
				c.AddStatMod(StatMod{Key: k, Dur: 6 * 60, Hitlag: true, Stat: attributes.EM, Val: v})
			}
		}
	}
	s.OnReact(all(k30, 30), Burning, Bloom, LunarBloom, Quicken)
	s.OnReact(all(k20, 20), Aggravate, Spread, Hyperbloom, Burgeon)
}
