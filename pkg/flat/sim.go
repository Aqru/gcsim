// Package flat plays the same fights as pkg/core and the packages around it, hit by hit, for the
// teams whose every part has been moved to it. A team is built once per config and its fights
// start from a saved copy of that state, so a fight makes no garbage.
//
// It is derived from gcsim. Whatever is not known here refuses the team before the first fight.
package flat

import (
	"fmt"
	"math/rand"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type (
	// Setup moves a character, a weapon or a set into the team. It does what the gcsim
	// constructor does and returns what its Init does, or nil.
	Setup       func(s *Sim, c *Char, count int) (initialize func())
	Unsupported struct{ Why string }
)

func (u Unsupported) Error() string { return "flat: " + u.Why }

// Refuse gives the team back to gcsim; only while the team is built.
func Refuse(format string, a ...any) { panic(Unsupported{fmt.Sprintf(format, a...)}) }

const maxChars = info.MaxChars

type Sim struct {
	Ref   *core.Core // a gcsim core of the same team, for numbers that never change in a fight
	Chars []*Char
	Rand  *rand.Rand
	cfg   *info.ActionList
	keys  map[string]Key

	on           handlers
	state        // everything below is the fight
	ring         ring
	enemy        enemy
	hits         []*Hit
	cores        []seed // dendro cores, the oldest first
	gq           queue  // tasks of gadgets, before those of the characters
	cq           queue  // what gadgets do when they touch something, before everything else
	stamMods     []func(action.Action) float64
	near1, near3 *Pattern // circles of 1 and 3 around the enemy
	around5      *Pattern // of 5, without the enemy
	shields      []Shield
	shards       []shard // of crystallize, the oldest first
	pulled       []shard // those Navia has drawn in this fight
	shieldMods   mods[numVal]
	superKey     Key
	nightsoul    Key
	stK          stellarKeys
	moon         lunarRules
	drifts       []driftHit
	driftN       int
	public       map[string]Key // see PublicStatus
	fieldFn      [maxChars]func() float64
	lifts        bool // somebody makes jumps higher, see Lifts
	lifted       Key
	rules        stellarRules
	conduct      bool            // superconduct is stellar
	homes        map[string]bool // directories of the ports on the team
	starts       []func()
	draws        []func()       // see OnStart
	starting     bool           // see StartsNormal
	shared       map[string]any // see Shared
	stellarSwirl bool           // so is cryo swirl
	self1        bool           // the first of them reaches the player
	self5        *Pattern       // the swirl of what the player wears
	worn         Hit            // stands for the hit that swirls it
	free         []int32

	err    error
	end    int // last frame
	swapFr []int
	script stmtFn
	vars   []number
	ret    number // of the last function of the script
	reset  []func()
	built  []Construct // the oldest first
	// Bountiful, if set, tells whether the dendro cores of a character are bountiful ones
	Bountiful func(char int) bool

	OnHit func(h *Hit) // for checks
	tape  *tape
	OnAct func(char int, a action.Action) // for checks

	fnApply, fnSnap, fnLand, fnParticle, fnSetCD, fnReady, fnDrain, fnDrainPart, fnWane, fnECTick, fnCore, fnBloom, fnHyper, fnBurgeon, fnBurn, fnQuickBloom, fnShard, fnPull, fnGeo, fnField, fnVortex, fnStellar, fnDim, fnGleam, fnCloud, fnCloudAgain, fnDew, fnDrift, fnDriftHit Fn
}

type state struct {
	F      int
	active int

	stam     float64
	lastStam int
	swapCD   int
	utility  *Char // see UtilityDash
	scratch  attributes.Stats
	lures    []*Lure
	decoys   []*Decoy
	coreFrom *info.Circle // the decoy that blooms
	self     [attributes.Physical + 1]selfAura
	dashCD   int
	dashLock bool
	last     struct {
		char   int
		action action.Action
		params Params
	}

	anim      Anim
	busy      bool
	passed    int
	passedNor int
	started   int
	animState action.AnimationState
	swapTo    int

	delay      int
	over       bool
	lastEnergy int
	Total      float64

	status [maxKeys]int32

	naChance   [maxChars]float64
	naICD      int
	parts      [64]particle
	partN      int
	resLast    int // electro resonance
	playerICD  icds
	geoSrc     int // geo resonance
	geoOn      bool
	stellar    stellar
	lunar      lunar
	ticked     int // the last frame gadgets ticked in
	gadgets    int32
	bound      int // how many of built count for the limit, the first ones
	droplets   [3 * MaxDroplets]droplet
	dropletN   int
	otherSwirl attributes.Element
	hurtBy     attacks.AttackTag
	airborne   player.AirborneSource
	jumpMod    int // bits of characters whose jumps a vortex has changed
}

type particle struct {
	num float64
	ele attributes.Element
}

type handlers struct {
	apply     []func(h *Hit)
	hit       []func(h *Hit)
	damage    []func(h *Hit)
	react     [nReact][]func(h *Hit)
	swap      []func(prev, next int)
	change    []func(prev, next action.AnimationState)
	particle  []func(num float64)
	energy    []func(c *Char, pre, amt float64, isParticle bool)
	drained   []func(c *Char, pre, amt float64)
	hpDrain   []func(Drained)
	preDrain  []func(Drained) float64
	heal      []func(Healed)
	shielded  []func(*Shield)
	playerHit []func()
	debt      []func(char int, change float64)
	burst     []func(*Hit)
	consume   []func(char int, points float64)
	generate  []func(char int, points float64)
	broken    []func(*Shield)
	worn      []func()
	killed    []func(h *Hit)
	contrib   []func(h *Hit)
	harmony   []func(h *Hit)
	core      []func()
	vortex    []func()
	release   []func(char int)
	detonate  []func()
	exec      []func(char int, a action.Action)
	built     []func()
	tick      []func()
	awake     []func() bool
	use       [action.EndActionType][]func()
}

// React is a reaction that others can listen to.
type React uint8

const (
	Overload React = iota
	Vaporize
	ElectroCharged
	Aggravate
	Spread
	Quicken
	Bloom
	Hyperbloom
	Burgeon
	Burning
	Superconduct
	Melt
	Freeze
	Shatter
	SwirlElectro
	SwirlPyro
	SwirlHydro
	SwirlCryo
	CrystallizeElectro
	CrystallizeHydro
	CrystallizeCryo
	CrystallizePyro
	StellarConduct
	StellarSwirl
	LunarCharged
	LunarBloom
	LunarCrystallize
	OtherSwirl // of what the player wears or a lure carries: the enemy has no part in it
	// the same of a decoy with an aura
	OtherQuicken
	OtherBloom
	OtherLunarBloom
	OtherBurning
	nReact
)

// AnyReaction is what gcsim keeps between ReactionEventStartDelim and ReactionEventEndDelim.
var AnyReaction = func() (r []React) {
	for i := range nReact {
		r = append(r, i)
	}
	return r
}()

// EnemyReaction is AnyReaction without those that happen to something else.
var EnemyReaction = func() (r []React) {
	for _, x := range AnyReaction {
		if x != Hyperbloom && x != Burgeon && x < OtherSwirl {
			r = append(r, x)
		}
	}
	return r
}()

func (s *Sim) OnReact(f func(h *Hit), r ...React) {
	for _, x := range r {
		s.on.react[x] = append(s.on.react[x], f)
	}
}

// OtherSwirled is the element of the OtherSwirl that is being told about.
func (s *Sim) OtherSwirled() attributes.Element { return s.otherSwirl }

// OnReady runs after the init of everybody, before the first fight: OnInitialize of gcsim.
func (s *Sim) OnReady(f func()) { s.starts = append(s.starts, f) }

// OnAimRelease runs when somebody shoots while the animation of the aim goes on.
func (s *Sim) OnAimRelease(f func(char int)) { s.on.release = append(s.on.release, f) }

// AimRelease tells about it.
func (s *Sim) AimRelease(char int) {
	for _, f := range s.on.release {
		f(char)
	}
}

// ToDeath tells that the enemy has HP to lose, damage mode of gcsim.
func (s *Sim) ToDeath() bool { return s.enemy.mortal }

// EnemyHPRatio is 1 for an enemy that cannot die.
func (s *Sim) EnemyHPRatio() float64 {
	if !s.enemy.mortal {
		return 1
	}
	return s.enemy.hp / s.enemy.maxHP
}

func (s *Sim) OnEnemyHit(f func(h *Hit))    { s.on.hit = append(s.on.hit, f) }
func (s *Sim) OnEnemyDamage(f func(h *Hit)) { s.on.damage = append(s.on.damage, f) }

// OnTick runs f at the end of every frame that is played; none is skipped while awake.
func (s *Sim) OnTick(awake func() bool, f func()) {
	s.on.awake = append(s.on.awake, awake)
	s.on.tick = append(s.on.tick, f)
}
func (s *Sim) OnSwap(f func(prev, next int)) { s.on.swap = append(s.on.swap, f) }

// StateChange tells everybody about a change that no action makes.
func (s *Sim) StateChange(prev, next action.AnimationState) { s.changed(prev, next) }

func (s *Sim) OnStateChange(f func(prev, next action.AnimationState)) {
	s.on.change = append(s.on.change, f)
}
func (s *Sim) OnHPDrain(f func(Drained))       { s.on.hpDrain = append(s.on.hpDrain, f) }
func (s *Sim) OnHeal(f func(Healed))           { s.on.heal = append(s.on.heal, f) }
func (s *Sim) OnUse(a action.Action, f func()) { s.on.use[a] = append(s.on.use[a], f) }

// OnExec runs after an action has started, whoever does it.
func (s *Sim) OnExec(f func(char int, a action.Action)) { s.on.exec = append(s.on.exec, f) }

// OnStart runs in every fight before its first frame, for what gcsim draws from Rand in Init.
func (s *Sim) OnStart(f func()) { s.draws = append(s.draws, f) }

// Segmented tells OnStateChange that the action only goes on with the one before.
func (s *Sim) Segmented() bool { return s.anim.Segmented }

func (s *Sim) OnParticle(f func()) { s.OnParticles(func(float64) { f() }) }

// OnParticles is OnParticle that tells how many there are, not always a whole number.
func (s *Sim) OnParticles(f func(num float64)) { s.on.particle = append(s.on.particle, f) }

// OnKill runs after the hit that kills the enemy; the fight ends with the frame.
func (s *Sim) OnKill(f func(h *Hit)) { s.on.killed = append(s.on.killed, f) }

// OnEnergy runs after every change of energy except the cost of a burst.
func (s *Sim) OnEnergy(f func(c *Char, pre, amt float64, isParticle bool)) {
	s.on.energy = append(s.on.energy, f)
}

// OnEnergyBurst runs when a burst takes the energy of c.
func (s *Sim) OnEnergyBurst(f func(c *Char, pre, amt float64)) {
	s.on.drained = append(s.on.drained, f)
}

type (
	Drained struct {
		Char     int
		Amount   float64
		External bool
	}
	// Healed is one character of a heal; To is whom the heal was for, -1 for everybody.
	Healed struct {
		Caller, Target, To int
		Amount, Over       float64
		Full               float64 // before the bond of life took its part
	}
)

// Moonsign is the moonsign level of the team.
func (s *Sim) Moonsign() int { return s.Ref.Player.GetMoonsignLevel() }

// Key gives the number of a status name.
func (s *Sim) Key(name string) Key {
	k, ok := s.keys[name]
	if !ok {
		if len(s.keys) == maxKeys {
			Refuse("too many statuses")
		}
		k = Key(len(s.keys))
		s.keys[name] = k
	}
	return k
}

// PublicStatus is Key for a status of the field that scripts can read as .status.name.
func (s *Sim) PublicStatus(name string) Key {
	if s.public == nil {
		s.public = map[string]Key{}
	}
	s.public[name] = s.Key(name)
	return s.public[name]
}

// Keep makes *p a part of the fight: every fight starts with the value it has when the team is ready.
func Keep[T any](s *Sim, p *T) *T {
	s.reset = append(s.reset, nil)
	i := len(s.reset) - 1
	s.reset[i] = func() {
		v := *p
		s.reset[i] = func() { *p = v }
	}
	return p
}

// Shared is state that several characters have in common: the first one who asks makes it.
func Shared[T any](s *Sim, name string, first func() *T) *T {
	if p, ok := s.shared[name]; ok {
		return p.(*T)
	}
	p := first()
	if s.shared == nil {
		s.shared = map[string]any{}
	}
	s.shared[name] = p
	return Keep(s, p)
}

func keepSlice[T any](s *Sim, p *[]T) {
	s.reset = append(s.reset, nil)
	i := len(s.reset) - 1
	s.reset[i] = func() {
		v := append([]T(nil), *p...)
		s.reset[i] = func() { *p = append((*p)[:0], v...) }
	}
}

type Char struct {
	S                                                   *Sim
	Ref                                                 *character.CharWrapper
	Index                                               int
	Base                                                info.CharacterBase
	Cons                                                int
	BaseStats                                           attributes.Stats
	Class                                               info.WeaponClass
	Refine                                              int
	EnergyMax                                           float64
	NormalHits                                          int
	Attack, Charge, Aim, Skill, Burst, Dash, Jump, Walk func(p Params) Anim
	LowPlunge, HighPlunge                               func(p Params) Anim // from the air only, see Fail
	// Infuse, if set, may change the element of a snapshotted hit
	Infuse func(ai *Info)
	// InSnapshot, if set, may change a snapshotted hit and its stats, after Infuse
	InSnapshot func(ai *Info, st *attributes.Stats)
	// Flies says that every plunge is ported, that after a jump beside Xianyun too, see Plunges
	Flies bool
	// Check refuses the parameters of an action that are not known
	Check func(a action.Action, p Params)
	// Stam overrides the cost of an action
	Stam func(a action.Action) float64
	// NoStam, if set, tells that a charged attack with these parameters costs nothing
	NoStam func(p Params) bool
	// Ready, if set, makes an action ready whatever its cooldown is
	Ready func(a action.Action) bool
	// ReadyWith, if set, knows better than ActionReady whether an action with parameters is ready
	ReadyWith func(a action.Action, p Params) (ready, known bool)
	// Blocked, if set, makes an action not ready whatever its cooldown is
	Blocked func(a action.Action) bool
	// NoHeal, if set, tells when a heal of so much gives the character nothing
	NoHeal  func(amt float64) bool
	Fields  map[string]func() int                     // what Condition of gcsim knows about this character
	Numbers map[string]func() float64                 // the same, not whole
	Mixed   map[string]func() (v float64, whole bool) // now a whole number, now not
	// TwinSkill: what shortens the cooldown of the skill does the same to that of SpecialSkill
	TwinSkill bool
	// AliasToo: what shortens the cooldown that Alias gives does the same to that of the action itself
	AliasToo bool
	// Alias, if set, says whose cooldown is meant when somebody asks for that of an action
	Alias func(a action.Action) action.Action
	// Invalid, if set, tells an action that gcsim gives an error for at this moment
	Invalid func(next action.Action) error
	// KeepsNormals, if set, tells that other actions do not start the normal attacks anew now
	KeepsNormals func() bool
	// FreeCharge allows a charged attack without a normal one before it
	FreeCharge bool
	// N0Xingqiu and N0Yelan are the character's AnimationStartDelay
	N0Xingqiu, N0Yelan int
	// N0, if set, brings them up to date before somebody asks
	N0                func()
	ParticleDelay     int
	fnDash            Fn
	dashLen, dashJump int
	falls             bool // see Plunges
	ns                *Nightsoul

	talents [3]int
	params  Params // of the character, until somebody asks for them
	wparams Params // of the weapon, until it is asked for them

	charState
	stats   mods[statVal]
	attack  mods[attackVal]
	react   mods[reactVal]
	cdmod   mods[cdVal]
	healmod mods[numVal]
	queue   queue
}

type charState struct {
	Energy        float64
	NormalCounter int
	hp            float64                           // ratio
	debt          float64                           // bond of life
	frozen, lag   int                               // hitlag: the frames left and those behind
	cd            [action.ActionAttack + 1]cooldown // who has one for attacks blocks them, see Blocked
	infusion      infusion
	dashCD        int
	dashLock      bool
	// Sealed characters can't be swapped to; with a SealBreaker the swap is a skill of the active
	// character with these parameters
	Sealed      bool
	SealBreaker Params
	status      statuses
}

type cooldown struct {
	charges, extra int
	queue          [4]int
	n              int
	started        int
	src            int
}

type infusion struct {
	key      Key
	on       bool
	override bool
	ele      attributes.Element
	expiry   float64
	tags     uint64
}

type Params = map[string]int

// Anim is what gcsim calls action.Info.
type Anim struct {
	Frames     []int                        // when the action of the index can follow
	Fn         func(next action.Action) int // instead of Frames
	AtkSpd     float64
	Length     int
	CanQueue   int
	State      action.AnimationState
	Normalized func(next action.Action) bool
	OnRemoved  func(next action.AnimationState)
	Queued     func() // QueueAction of gcsim: runs QueuedAt frames of the animation later, unless it is replaced before
	QueuedAt   int
	Segmented  bool
	free       bool // not paused by hitlag
}

func (c *Char) TalentAttack() int { return c.talents[0] }
func (c *Char) TalentSkill() int  { return c.talents[1] }
func (c *Char) TalentBurst() int  { return c.talents[2] }

// InitTalentSkill is TalentSkill for what gcsim reads in Init: only the Init of Skirk gives her passive to the team.
func (c *Char) InitTalentSkill() int {
	if c.Ref.Tags[keys.SkirkPassive] > 0 {
		for _, x := range c.S.Ref.Player.Chars()[c.Index:] {
			if x.Base.Key == keys.Skirk && x.Index() != c.Index {
				return c.talents[1] - 1
			}
		}
	}
	return c.talents[1]
}

func (c *Char) QueueTask(fn Fn, arg, delay int) {
	if delay == 0 {
		fn(arg)
		return
	}
	c.queue.add(c.S.F, fn, arg, delay)
}

// TimePassed is the time of the character: that of the fight without the frames of hitlag.
func (c *Char) TimePassed() int { return c.S.F - c.lag }

func (s *Sim) Active() int       { return s.active }
func (s *Sim) ActiveChar() *Char { return s.Chars[s.active] }
func (s *Sim) StateStart() int   { return s.started }
func (s *Sim) State() action.AnimationState {
	if !s.busy {
		return action.Idle
	}
	return s.animState
}
func (s *Sim) LastAction() (char int, a action.Action) { return s.last.char, s.last.action }

// LastParams are those of LastAction.
func (s *Sim) LastParams() Params { return s.last.params }

// WeaponParam is a parameter of the weapon. A weapon with parameters nobody asks for is refused.
func (c *Char) WeaponParam(name string) int {
	v := c.wparams[name]
	delete(c.wparams, name)
	return v
}

// WeaponParamOr is WeaponParam that is def when the config does not have it.
func (c *Char) WeaponParamOr(name string, def int) int {
	if _, ok := c.wparams[name]; !ok {
		return def
	}
	return c.WeaponParam(name)
}

// Fail ends the fight: gcsim gives an error here.
func (s *Sim) Fail(err error) { s.err = err }

// OnPreHPDrain runs before a drain and gives what is left of it.
func (s *Sim) OnPreHPDrain(f func(Drained) float64) { s.on.preDrain = append(s.on.preDrain, f) }

// OnPlayerHit is for hits on the active character, through a shield too.
func (s *Sim) OnPlayerHit(f func()) { s.on.playerHit = append(s.on.playerHit, f) }

// HurtBy is the tag of the hit that OnPlayerHit tells about.
func (s *Sim) HurtBy() attacks.AttackTag { return s.hurtBy }

func (s *Sim) StatusAdd(k Key, dur int) { s.status[k] = int32(s.F + dur) }
func (s *Sim) StatusDuration(k Key) int { return max(int(s.status[k])-s.F, 0) }

// StatusExtend does nothing to a status that is over.
func (s *Sim) StatusExtend(k Key, n int) {
	if int(s.status[k]) > s.F {
		s.status[k] += int32(n)
	}
}

// AddStamPercentMod changes the stamina cost of actions, for the whole fight.
func (s *Sim) AddStamPercentMod(f func(action.Action) float64) { s.stamMods = append(s.stamMods, f) }

// UtilityDash is the cheaper dash that several characters give; it does not stack.
func (s *Sim) UtilityDash(c *Char) {
	if s.utility == nil {
		s.AddStamPercentMod(func(a action.Action) float64 {
			if a == action.ActionDash && s.utility.HPRatio() > 0 {
				return -0.2
			}
			return 0
		})
	}
	s.utility = c
}

func (s *Sim) Stam() float64       { return s.stam }
func (s *Sim) UseStam(amt float64) { s.useStam(amt) }

// PauseStam stops the regeneration of stamina until ResumeStam or the next use of it.
func (s *Sim) PauseStam() (was int) {
	was = s.lastStam
	s.lastStam = never
	return was
}

func (s *Sim) ResumeStam(was int) { s.lastStam = was }

// LastStamUse is the frame after which stamina comes back in a while.
func (s *Sim) LastStamUse() int     { return s.lastStam }
func (s *Sim) SetLastStamUse(f int) { s.lastStam = f }

// RestoreStam gives stamina back.
func (s *Sim) RestoreStam(v float64) { s.stam = min(s.stam+v, 240) }

// StamPercent is what a stamina cost is multiplied by.
func (s *Sim) StamPercent(a action.Action) float64 {
	r := 0.0 // gcsim adds them up before the 1
	for _, f := range s.stamMods {
		r += f(a)
	}
	return max(1+r, 0)
}

// SetSwapCD changes the frames before a swap is possible.
func (s *Sim) SetSwapCD(n int) { s.swapCD = n }

// QueueGadgetTask runs fn when gadgets tick: after the enemy, before the characters.
func (s *Sim) QueueGadgetTask(fn Fn, arg, delay int) {
	s.gq.addAs(s.newGadget(), s.F, fn, arg, delay)
}

// newGadget is the place of a new gadget in the order in which they tick.
func (s *Sim) newGadget() int32 {
	s.gadgets++
	return s.gadgets
}

// QueueTouchTask runs fn when gcsim looks which gadgets touch the player or the enemy: before
// everything else in a frame.
func (s *Sim) QueueTouchTask(fn Fn, arg, delay int) { s.cq.add(s.F, fn, arg, delay) }

func (s *Sim) StatusDelete(k Key) { s.status[k] = 0 }

// Pattern is where an attack hits. Nobody moves in a fight the package accepts, so whether it
// reaches the enemy is known at once; the shape stays for the dendro cores.
type Pattern struct {
	miss   bool
	self   bool // reaches the player
	circle *info.Circle
	rect   *info.Rectangle
	core   int32 // the attack is on this dendro core alone, see OnCoreAlone
}

func (s *Sim) Pattern(p info.AttackPattern) *Pattern {
	ok, _ := s.Ref.Combat.PrimaryTarget().AttackWillLand(p)
	self, _ := s.Player().AttackWillLand(p)
	r := &Pattern{miss: !ok, self: self}
	switch v := p.Shape.(type) {
	case *info.Circle:
		r.circle = v
	case *info.Rectangle:
		r.rect = v
	default:
		Refuse("pattern %T", v)
	}
	return r
}

// MovePattern takes the circle of a pattern to another place, during a fight too. No attack with
// the pattern may be on its way.
func (s *Sim) MovePattern(p *Pattern, to info.Point) {
	p.circle.SetPos(to)
	p.miss = !s.Target().Shape().IntersectCircle(*p.circle)
	p.self = s.Player().Shape().IntersectCircle(*p.circle)
}

// Slots carry numbers to tasks, whose argument is an int. A slot is used again after 256 others.
type Slots struct {
	v [256]float64
	n int
}

func (l *Slots) Put(x float64) int {
	i := l.n & 255
	l.n++
	l.v[i] = x
	return i
}

func (l *Slots) Get(i int) float64 { return l.v[i] }

// Player and Target are for patterns.
func (s *Sim) Player() info.Target { return s.Ref.Combat.Player() }
func (s *Sim) Target() info.Target { return s.Ref.Combat.PrimaryTarget() }

func (s *Sim) QueueParticle(num float64, ele attributes.Element, delay int) {
	if delay == 0 {
		s.distribute(particle{num, ele})
		return
	}
	i := s.partN & (len(s.parts) - 1)
	s.partN++
	s.parts[i] = particle{num, ele}
	s.After(s.fnParticle, i, delay)
}

func (s *Sim) distribute(p particle) {
	for i, c := range s.Chars {
		r := 1.0
		if i != s.active {
			r = 1.0 - 0.1*float64(len(s.Chars))
		}
		amt := 1.0
		switch p.ele {
		case c.Base.Element:
			amt = 3
		case attributes.NoElement:
			amt = 2
		}
		amt *= r
		amt = amt * c.Stat(attributes.ER) * p.num
		pre := c.Energy
		c.Energy = min(c.Energy+amt, c.EnergyMax)
		for _, f := range s.on.energy {
			f(c, pre, amt, true)
		}
	}
	for _, f := range s.on.particle {
		f(p.num)
	}
}

func (c *Char) AddEnergy(e float64) {
	pre := c.Energy
	c.Energy += e
	if c.Energy > c.EnergyMax {
		c.Energy = c.EnergyMax
	}
	if c.Energy < 0 {
		c.Energy = 0
	}
	for _, f := range c.S.on.energy {
		f(c, pre, e, false)
	}
}

// ConsumeEnergyPartial is ConsumeEnergy of a burst that costs less; the delay is not 0.
func (c *Char) ConsumeEnergyPartial(delay int, amt float64) {
	c.S.After(c.S.fnDrainPart, c.Index|int(amt)<<4, delay)
}

// SpendEnergy takes a part of the energy for a burst.
func (c *Char) SpendEnergy(amt float64) {
	pre := c.Energy
	c.Energy = max(c.Energy-amt, 0)
	for _, f := range c.S.on.drained {
		f(c, pre, amt)
	}
}

func (c *Char) ConsumeEnergy(delay int) {
	if delay == 0 {
		c.S.drain(c.Index)
		return
	}
	c.S.After(c.S.fnDrain, c.Index, delay)
}

func (s *Sim) drain(i int) { s.Chars[i].SpendEnergy(s.Chars[i].EnergyMax) }

// health

func (c *Char) HPRatio() float64  { return c.hp }
func (c *Char) HP() float64       { return c.hp * c.MaxHP() }
func (c *Char) setHP(amt float64) { c.hp = min(max(amt/c.MaxHP(), 0), 1) }
func (c *Char) SetHP(amt float64) { c.setHP(amt) }

func (s *Sim) Heal(caller, target int, amount, bonus float64) {
	if target >= 0 {
		s.Chars[target].heal(caller, target, amount, bonus)
		return
	}
	for _, c := range s.Chars {
		c.heal(caller, target, amount, bonus)
	}
}

// HealPercent heals everybody by a part of their own max HP.
func (s *Sim) HealPercent(caller int, part, bonus float64) {
	for _, c := range s.Chars {
		c.heal(caller, -1, c.MaxHP()*part, bonus)
	}
}

func (c *Char) healBonus() float64 {
	v := 0.0
	for i := range c.healmod.m {
		if m := &c.healmod.m[i]; m.counts(c.S.F) {
			v += m.val()
		}
	}
	return v
}

func (c *Char) heal(caller, to int, hp, bonus float64) {
	amt := hp * (1 + c.healBonus() + bonus)
	prev := c.HP()
	heal := 0.0
	if c.NoHeal == nil || !c.NoHeal(amt) {
		heal = max(amt-c.debt, 0)
		c.AddDebt(-amt)
		c.setHP(c.HP() + heal)
	}
	over := max(prev+heal-c.MaxHP(), 0)
	for _, f := range c.S.on.heal {
		f(Healed{caller, c.Index, to, heal, over, amt})
	}
}

// Debt is the bond of life.
func (c *Char) Debt() float64 { return c.debt }

// AddDebt is gcsim's ModifyHPDebtByAmount.
func (c *Char) AddDebt(amt float64) {
	if amt == 0 {
		return
	}
	pre := c.debt
	c.debt = min(max(c.debt+amt, 0), 2*c.MaxHP())
	for _, f := range c.S.on.debt {
		f(c.Index, pre-c.debt)
	}
}

func (c *Char) AddDebtRatio(r float64) { c.AddDebt(r * c.MaxHP()) }

// OnDebt runs when the bond of life was to change; a positive change is one that made it smaller.
func (s *Sim) OnDebt(f func(char int, change float64)) { s.on.debt = append(s.on.debt, f) }

// DrainExternal is a drain that the character did not ask for.
func (s *Sim) DrainExternal(char int, amt float64) {
	s.drainHP(Drained{Char: char, Amount: amt, External: true})
}

func (s *Sim) Drain(char int, amt float64) { s.drainHP(Drained{Char: char, Amount: amt}) }

func (s *Sim) drainHP(d Drained) {
	for _, f := range s.on.preDrain {
		d.Amount = f(d)
	}
	c := s.Chars[d.Char]
	c.setHP(c.HP() - d.Amount)
	for _, f := range s.on.hpDrain {
		f(d)
	}
}

// cooldowns

// SpecialSkill has a cooldown of its own, see Alias.
const SpecialSkill = action.InvalidAction

func (c *Char) of(a action.Action) action.Action {
	if c.Alias != nil {
		return c.Alias(a)
	}
	return a
}

func (c *Char) SetNumCharges(a action.Action, n int) { c.cd[a].extra, c.cd[a].charges = n-1, n }

func (c *Char) SetCDWithDelay(a action.Action, dur, delay int) {
	if delay == 0 {
		c.SetCD(a, dur)
		return
	}
	c.S.After(c.S.fnSetCD, c.Index<<4|int(a)|dur<<8, delay)
}

func (c *Char) SetCD(a action.Action, dur int) {
	d := &c.cd[a]
	d.queue[d.n] = c.cdLength(a, dur)
	d.n++
	if d.n == 1 {
		c.startCD(a)
	}
	d.charges--
	if d.charges < 0 {
		panic(broken("unexpected charges less than 0"))
	}
}

// DiscardCD puts a cooldown of dur in the place of the one that goes on, if there is one: behind those that wait.
func (c *Char) DiscardCD(a action.Action, dur int) {
	d := &c.cd[a]
	if d.charges == 1+d.extra || d.n == 0 {
		return
	}
	d.pop()
	d.queue[d.n] = c.cdLength(a, dur)
	d.n++
	c.startCD(a)
}

func (c *Char) cdLength(a action.Action, dur int) int {
	x := 1.0
	old := false
	if a == SpecialSkill {
		a = action.ActionSpecialSkill
	}
	for i := range c.cdmod.m {
		if m := &c.cdmod.m[i]; m.counts(c.S.F) {
			x += m.val(a)
		} else {
			old = true
		}
	}
	if old {
		c.cdmod.drop(c.S.F)
	}
	return int(float64(dur) * x)
}

func (c *Char) startCD(a action.Action) {
	d := &c.cd[a]
	if d.n == 0 {
		return
	}
	d.started = c.S.F
	d.src++
	c.S.After(c.S.fnReady, c.Index<<4|int(a)|d.src<<8, d.queue[0])
}

func (s *Sim) ready(arg int) {
	c, a := s.Chars[arg>>4&15], action.Action(arg&15)
	d := &c.cd[a]
	if d.src != arg>>8 {
		return
	}
	d.pop()
	d.charges++
	c.startCD(a)
}

func (d *cooldown) pop() {
	copy(d.queue[:], d.queue[1:])
	d.n--
}

func (c *Char) ResetCD(a action.Action) {
	b := c.of(a)
	c.resetCD(b)
	if b != a && c.AliasToo {
		c.resetCD(a)
	}
	if a == action.ActionSkill && c.TwinSkill {
		c.resetCD(SpecialSkill)
	}
}

func (c *Char) resetCD(a action.Action) {
	d := &c.cd[a]
	if d.charges == 1+d.extra {
		return
	}
	d.charges++
	d.pop()
	d.started = c.S.F
	d.src++
	c.startCD(a)
}

func (c *Char) ReduceCD(a action.Action, n int) {
	b := c.of(a)
	c.reduceCD(b, n)
	if b != a && c.AliasToo {
		c.reduceCD(a, n)
	}
	if a == action.ActionSkill && c.TwinSkill {
		c.reduceCD(SpecialSkill, n)
	}
}

func (c *Char) reduceCD(a action.Action, n int) {
	d := &c.cd[a]
	if d.charges == 1+d.extra {
		return
	}
	left := d.started + d.queue[0] - c.S.F
	if n >= left {
		c.resetCD(a)
		return
	}
	d.queue[0] = left - n
	c.startCD(a)
}

func (c *Char) Cooldown(a action.Action) int {
	a = c.of(a)
	d := &c.cd[a]
	if d.n == 0 {
		return 0
	}
	return d.started + d.queue[0] - c.S.F
}

func (c *Char) Charges(a action.Action) int { return c.cd[c.of(a)].charges }

// ActionReady is gcsim's: energy and cooldown, but not the animation.
func (c *Char) ActionReady(a action.Action) bool {
	if c.Ready != nil && c.Ready(a) {
		return true
	}
	if c.Blocked != nil && c.Blocked(a) {
		return false
	}
	switch a {
	case action.ActionBurst:
		return c.Energy == c.EnergyMax && c.cd[a].charges > 0
	case action.ActionSkill:
		return c.cd[c.of(a)].charges > 0
	case action.ActionCharge:
		return c.S.stam >= c.stamCost(a)
	case action.ActionDash:
		s := c.S
		if s.stam < c.stamCost(a) {
			return false
		}
		if s.active == c.Index {
			return !s.dashLock || s.dashCD <= s.F
		}
		return !c.dashLock || c.dashCD <= 0
	}
	return true
}

// weapon infusion

func (c *Char) AddInfusion(k Key, ele attributes.Element, dur int, override bool, tags uint64) {
	i := &c.infusion
	if !i.override && i.expiry > float64(c.S.F) {
		return
	}
	*i = infusion{key: k, on: true, ele: ele, expiry: float64(c.S.F + dur), override: override, tags: tags}
	if dur == -1 {
		i.expiry = -1
	}
}

func (c *Char) InfusionIsActive(k Key) bool {
	i := &c.infusion
	return i.on && i.key == k && (i.expiry >= float64(c.S.F) || i.expiry <= -1)
}

func (c *Char) hitlag(factor, dur float64) {
	n := ceil(dur * (1 - factor))
	if n > c.frozen {
		ext := n - c.frozen
		c.frozen = n
		f := c.S.F
		c.status.extend(f, ext)
		c.stats.extend(f, ext)
		c.attack.extend(f, ext)
		c.react.extend(f, ext)
		c.cdmod.extend(f, ext)
		c.healmod.extend(f, ext)
		c.queue.extend(ext)
	}
	if i := &c.infusion; i.expiry >= float64(c.S.F) && i.expiry != -1 {
		i.expiry += dur * (1 - factor)
	}
	if s := c.S; s.dashCD > s.F {
		s.dashCD += n
	}
}

func ceil(x float64) int {
	n := int(x)
	if float64(n) < x {
		n++
	}
	return n
}

// OnApply runs before an attack reaches the enemy or the player.
func (s *Sim) OnApply(f func(h *Hit)) { s.on.apply = append(s.on.apply, f) }
