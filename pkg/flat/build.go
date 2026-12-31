package flat

import (
	"errors"
	"maps"
	"math/rand"
	"slices"
	"sync"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
)

// New builds the team of a gcsim core that simulation.New has just set up. The error is an
// Unsupported if any part of the config is not known here.
func New(ref *core.Core, cfg *info.ActionList, script ast.Node) (s *Sim, err error) {
	defer func() {
		switch r := recover().(type) {
		case nil:
		case Unsupported:
			s, err = nil, r
		default:
			panic(r)
		}
	}()
	st := &cfg.Settings
	switch {
	case coreSource != liveCore && !PlayStale:
		Refuse("the core of gcsim has changed since the port")
	case st.IgnoreBurstEnergy, st.LateDecision:
		Refuse("settings")
	case cfg.HurtSettings.Active, cfg.EnergySettings.Active && cfg.EnergySettings.Once:
		Refuse("hurt or energy once")
	case len(cfg.Targets) != 1:
		Refuse("%v targets", len(cfg.Targets))
	case cfg.Targets[0].ParticleDrops != nil:
		Refuse("particles from the enemy")
	}
	s = blank()
	s.Ref, s.cfg = ref, cfg
	s.stam = maxStam
	switch {
	case st.DamageMode && st.DamageModeDuration == 0:
		s.end = 10 * 60 * 60
	case st.DamageMode:
		s.end = int(st.DamageModeDuration * 60)
	case st.Duration == 0:
		s.end = 90 * 60
	default:
		s.end = int(st.Duration * 60)
	}
	s.swapTo = -1
	s.active = ref.Player.Active()
	s.swapFr = frames.InitAbilSlice(st.Delays.Swap)
	s.ring.cur = idle
	s.lastEnergy = cfg.EnergySettings.LastEnergyDrop
	s.fnApply = func(i int) { s.apply(s.hits[i]) }
	s.fnSnap = s.snapThen
	s.fnLand = s.land
	s.fnParticle = func(i int) { s.distribute(s.parts[i]) }
	s.fnSetCD = func(x int) { s.Chars[x>>4&15].SetCD(action.Action(x&15), x>>8) }
	s.fnReady = s.ready
	s.fnDim = s.dim
	s.fnDrain = s.drain
	s.fnDrainPart = func(x int) { s.Chars[x&15].SpendEnergy(float64(x >> 4)) }
	s.fnWane = s.wane
	s.fnECTick = s.ecTicker
	s.fnCore = s.addCore
	s.fnBloom = s.bloom
	s.fnHyper = s.hyperbloom
	s.fnBurgeon = s.burgeon
	s.fnBurn = s.burnTick
	s.fnQuickBloom = s.quickenBloom
	s.fnShard, s.fnPull = s.addShard, s.pullIn
	s.fnGeo = s.geoTick
	s.superKey = s.Key("superconduct-phys-shred")
	s.stellarInit()
	s.lunarInit()
	s.lifted = s.Key(player.XianyunAirborneBuff)
	s.nightsoul = s.Key(nightsoulBlessing)
	s.reactionPatterns()
	s.gq.next, s.cq.next = never, never

	e := &s.enemy
	e.level = cfg.Targets[0].Level
	for k, v := range cfg.Targets[0].Resist {
		e.base[k] = v
	}
	e.queue.next = never
	e.ecTick = -1
	e.overloadGCD, e.shatterGCD, e.superGCD, e.crystalGCD = -1, -1, -1, -1
	e.decay[auFrozen] = frozenDecay
	e.freezeRes = cfg.Targets[0].FreezeResist
	e.burnTick = -1
	if t := &cfg.Targets[0]; st.DamageMode {
		e.mortal, e.maxHP, e.hp = true, t.HP, t.HP
		if t.ParticleDropThreshold > 0 {
			e.dropEvery, e.drop = t.ParticleDropThreshold, particle{t.ParticleDropCount, t.ParticleElement}
		}
	}

	var inits []func()
	later := func(f func()) {
		if f != nil {
			inits = append(inits, f)
		}
	}
	for i := range cfg.Characters {
		c := s.char(i)
		s.Chars = append(s.Chars, c)
		s.fieldFn[i] = func() float64 {
			if !c.StatusIsActive(s.stK.field) {
				return 0
			}
			return fieldBuff[s.stellar.stacks]
		}
	}
	s.homes = map[string]bool{}
	for i, p := range cfg.Characters {
		c := s.Chars[i]
		c.wparams = maps.Clone(p.Weapon.Params)
		c.params = maps.Clone(p.Params)
		later(s.setup(chars[p.Base.Key], "character", p.Base.Key)(s, c, 0))
		later(s.setup(weapons[p.Weapon.Key], "weapon", p.Weapon.Key)(s, c, 0))
		if len(c.wparams) > 0 {
			Refuse("parameters of the weapon of %v", c.Base.Key)
		}
		for _, k := range slices.Sorted(maps.Keys(p.Sets)) {
			if len(p.SetParams[k]) > 0 {
				Refuse("parameters of %v", k)
			}
			later(s.setup(sets[k], "set", k)(s, c, p.Sets[k]))
		}
	}
	s.resonance()
	s.normalEnergy()
	s.startEnergy(cfg.Characters)
	for _, f := range inits {
		f()
	}
	for _, f := range s.starts {
		f()
	}
	s.nightsoulBurst()
	s.ascendantGleam()
	s.fightParams(cfg.Characters)
	for _, c := range s.Chars {
		if c.Attack == nil || c.EnergyMax != c.Ref.EnergyMax || c.NormalHits != c.Ref.NormalHitNum {
			Refuse("%v is not ported right", c.Base.Key)
		}
		c.hp = 1
	}
	s.compile(script)
	if s.stellarSwirl { // Jean's field would make a stellar swirl of the cryo on the player
		var jean, cryo bool
		for _, c := range s.Chars {
			jean = jean || c.Base.Key == keys.Jean
			cryo = cryo || c.Base.Key == keys.Layla || c.Base.Key == keys.Citlali
		}
		if jean && cryo {
			Refuse("jean's stellar swirl of the player's own cryo")
		}
	}
	s.keep()
	return s, nil
}

func (s *Sim) char(i int) *Char {
	r := s.Ref.Player.Chars()[i]
	c := &Char{
		S: s, Ref: r, Index: i, Base: r.Base, Cons: r.Base.Cons, BaseStats: r.BaseStats,
		Class: r.Weapon.Class, Refine: r.Weapon.Refine, ParticleDelay: r.ParticleDelay,
		talents: [3]int{r.TalentLvlAttack(), r.TalentLvlSkill(), r.TalentLvlBurst()},
	}
	for a := range c.cd {
		c.cd[a].charges = 1
	}
	c.queue.next = never
	c.defaultMoves()
	return c
}

// keep saves the state every fight starts from.
func (s *Sim) keep() {
	if len(s.hits) != len(s.free) {
		Refuse("an attack before the fight")
	}
	Keep(s, &s.state)
	keepSlice(s, &s.ring.pool)
	keepSlice(s, &s.ring.late)
	r := &s.ring
	free, seq := r.free, r.seq
	if r.busy != [ringSize / 64]uint64{} {
		Keep(s, &r.head)
		Keep(s, &r.tail)
		Keep(s, &r.busy)
	} else {
		s.reset = append(s.reset, func() {
			clear(r.head[:])
			clear(r.busy[:])
		})
	}
	s.reset = append(s.reset, func() { r.free, r.seq, r.cur, r.done = free, seq, idle, 0 })
	keepQueue := func(q *queue) {
		keepSlice(s, &q.t)
		Keep(s, &q.next)
	}
	keepQueue(&s.enemy.queue)
	keepQueue(&s.gq)
	keepQueue(&s.cq)
	keepSlice(s, &s.cores)
	keepSlice(s, &s.shields)
	keepSlice(s, &s.shards)
	keepSlice(s, &s.built)
	keepSlice(s, &s.pulled)
	keepSlice(s, &s.shieldMods.m)
	keepSlice(s, &s.enemy.res.m)
	keepSlice(s, &s.enemy.def.m)
	Keep(s, &s.enemy.enemyState)
	Keep(s, &s.enemy.auras)
	for _, c := range s.Chars {
		Keep(s, &c.charState)
		keepSlice(s, &c.stats.m)
		keepSlice(s, &c.attack.m)
		keepSlice(s, &c.react.m)
		keepSlice(s, &c.cdmod.m)
		keepSlice(s, &c.healmod.m)
		keepQueue(&c.queue)
	}
	for i := range s.reset { // the first call saves, the later ones restore
		s.reset[i]()
	}
}

// what a Sim leaves to the next one: memory that has grown and is in the cache
var used = sync.Pool{New: func() any { return &Sim{Rand: rand.New(&rng{})} }}

func blank() *Sim {
	s := used.Get().(*Sim)
	*s = Sim{
		Rand: s.Rand, keys: s.keys, hits: s.hits, free: s.free[:0], cores: s.cores[:0], shields: s.shields[:0], shards: s.shards[:0], built: s.built[:0], pulled: s.pulled[:0], gq: queue{t: s.gq.t[:0]}, cq: queue{t: s.cq.t[:0]},
		ring:  ring{pool: s.ring.pool[:0], late: s.ring.late[:0]},
		enemy: enemy{queue: queue{t: s.enemy.queue.t[:0]}},
		reset: s.reset[:0],
	}
	if s.keys == nil {
		s.keys = map[string]Key{}
	}
	clear(s.keys)
	s.keys[""] = 0 // a key nobody set must not mean a real one
	for i := range s.hits {
		s.free = append(s.free, int32(i))
	}
	return s
}

// Release gives the memory back. The Sim must not be used after that.
func (s *Sim) Release() { used.Put(s) }

// broken is a panic that gcsim has at the same place, and makes an error of.
type broken string

// Run plays the fight of the seed. The error is one of the script that gcsim meets too.
func (s *Sim) Run(seed int64) (dmg float64, err error) {
	defer func() {
		if r := recover(); r != nil {
			b, ok := r.(broken)
			if !ok {
				panic(r)
			}
			s.gq.cur, s.cq.cur = 0, 0
			dmg, err = s.Total, errors.New(string(b))
		}
	}()
	s.err = nil
	for _, f := range s.reset {
		f()
	}
	s.free = s.free[:0]
	for i := range s.hits {
		s.free = append(s.free, int32(i))
	}
	s.Rand.Seed(seed)
	for _, f := range s.draws {
		f()
	}
	if !s.frame() && s.script(s) != flowStop {
		if s.enemy.mortal { // such a fight ends with the script
			s.frame()
			return s.Total, s.err
		}
		for !s.step(never) {
		}
	}
	return s.Total, s.err
}

func (s *Sim) resonance() {
	if len(s.Chars) < 4 {
		return
	}
	n := map[attributes.Element]int{}
	for _, c := range s.Chars {
		n[c.Base.Element]++
	}
	for ele, k := range n {
		if k < 2 {
			continue
		}
		switch ele {
		case attributes.Pyro:
			for _, c := range s.Chars {
				c.AddStatMod(StatMod{Key: s.Key("pyro-res"), Dur: -1, Stat: attributes.ATKP, Val: 0.25})
			}
		case attributes.Hydro:
			for _, c := range s.Chars {
				c.AddStatMod(StatMod{Key: s.Key("hydro-res-hpp"), Dur: -1, Stat: attributes.HPP, Val: 0.25})
			}
		case attributes.Electro:
			s.OnReact(func(*Hit) {
				if s.F-s.resLast < 300 && s.resLast != 0 {
					return
				}
				s.distribute(particle{1, attributes.Electro})
				s.resLast = s.F
			}, Overload, Superconduct, StellarConduct, ElectroCharged, LunarCharged, Quicken, Aggravate, Hyperbloom)
		case attributes.Cryo:
			s.cryoResonance()
		case attributes.Anemo:
			s.anemoResonance()
		case attributes.Geo:
			s.geoResonance()
		case attributes.Dendro:
			s.dendroResonance()
		default:
			Refuse("%v resonance", ele)
		}
	}
}

// NoGadgets refuses a team that may leave gadgets on the field, for those whose attacks look for them.
func (s *Sim) NoGadgets(who string) {
	has := map[attributes.Element]bool{}
	for _, x := range s.Ref.Player.Chars() {
		has[x.Base.Element] = true
		switch x.Base.Key {
		case keys.Xiangling, keys.Neuvillette, keys.Odette, keys.Sandrone, keys.Lynette, keys.Lyney, keys.Sigewinne,
			keys.AetherHydro, keys.LumineHydro, keys.AetherDendro, keys.LumineDendro:
			Refuse("%v beside %v", who, x.Base.Key)
		}
	}
	if has[attributes.Geo] || has[attributes.Dendro] && has[attributes.Hydro] {
		Refuse("%v among gadgets", who)
	}
}
