package flat

import (
	"errors"
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player"
)

const (
	maxStam      = 240
	stamCDFrames = 90
	swapCDFrames = 60
)

// frame moves the fight one frame on and says whether it is over.
func (s *Sim) frame() bool {
	s.F++
	if s.cq.next <= int32(s.F) {
		s.cq.run(s.F)
	}
	e := &s.enemy
	if e.frozen > 0 {
		e.frozen--
		if e.queue.next <= int32(s.F) {
			e.queue.run(s.F)
		}
	} else {
		if e.queue.next <= int32(s.F) {
			e.queue.run(s.F)
		}
		e.owed++
		if e.live&(1<<auFrozen) != 0 {
			e.sync()
			s.tickFrozen()
		}
	}
	s.ticked = s.F
	if len(s.cores) > 0 && s.coresEnd() <= s.F {
		s.expireCores()
	}
	if s.gq.next <= int32(s.F) {
		s.gq.run(s.F)
	}
	if s.lunar.driftEnd == s.F {
		s.lunar.driftEnd = 0
	}
	if len(s.built) > 0 {
		s.expireConstructs()
	}

	if s.stam < maxStam && s.F-s.lastStam > stamCDFrames {
		s.stam = min(s.stam+25.0/60, maxStam)
	}
	if s.swapCD > 0 {
		s.swapCD--
	}
	if len(s.shields) > 0 {
		s.expireShields()
	}
	if s.busy {
		s.tickAnim()
	}
	if s.lunar.dewEnd >= s.F {
		s.GainPartialDew(1)
	}
	for _, c := range s.Chars {
		if c.frozen > 0 {
			c.frozen--
			c.lag++
		}
		if c.queue.next <= int32(s.F) {
			c.queue.run(s.F)
		}
	}
	s.runTasks()
	if en := &s.cfg.EnergySettings; en.Active && s.F-s.lastEnergy >= en.Start {
		d := s.Rand.Intn(max(en.End-en.Start, 1))
		s.lastEnergy = s.F + d
		s.energyDrop(float64(en.Amount), d)
	}
	for _, f := range s.on.tick {
		f()
	}
	s.over = s.F >= s.end || s.enemy.dead
	return s.over
}

// step moves the fight at least one frame and at most n frames on. The frames in which nothing
// can happen are taken together; n is how long the caller has nothing to look at.
func (s *Sim) step(n int) bool {
	if n > 1 {
		if n = s.quiet(n - 1); n > 0 {
			s.skip(n)
		}
	}
	return s.frame()
}

// quiet is the number of frames ahead in which no task, no animation change and no energy drop
// falls, at most n.
func (s *Sim) quiet(n int) int {
	if s.enemy.frozen > 0 || s.enemy.live&(1<<auFrozen) != 0 || len(s.ring.late) > 0 {
		return 0
	}
	for _, f := range s.on.awake {
		if f() {
			return 0
		}
	}
	next := min(s.enemy.queue.next, s.gq.next, s.cq.next)
	if len(s.cores) > 0 {
		next = min(next, int32(s.coresEnd()))
	}
	for i := range s.shields {
		next = min(next, int32(s.shields[i].Expires))
	}
	for i := range s.built {
		next = min(next, int32(s.built[i].Expiry))
	}
	for _, c := range s.Chars {
		if c.frozen > 0 {
			return 0
		}
		next = min(next, c.queue.next)
	}
	n = min(n, int(next)-s.F-1, s.end-s.F-1)
	if en := &s.cfg.EnergySettings; en.Active {
		n = min(n, s.lastEnergy+en.Start-s.F-1)
	}
	if s.busy {
		n = min(n, s.anim.Length-s.passed)
		if s.anim.Queued != nil {
			n = min(n, s.anim.QueuedAt-s.passed-1)
		}
		if s.swapTo >= 0 {
			n = min(n, s.cfg.Settings.Delays.Swap-s.passed-1)
		}
	}
	return s.ring.empty(s.F, n)
}

func (s *Sim) skip(n int) {
	if s.stam < maxStam {
		for f := max(s.F+1, s.lastStam+stamCDFrames+1); f <= s.F+n && s.stam < maxStam; f++ {
			s.stam = min(s.stam+25.0/60, maxStam)
		}
	}
	if s.lunar.dewEnd > s.F {
		s.dewFrames(n)
	}
	s.F += n
	s.ring.done = int32(s.F)
	s.swapCD = max(s.swapCD-n, 0)
	if s.busy {
		s.passed += n
		s.passedNor += n
	}
	s.enemy.owed += n
}

func (s *Sim) energyDrop(n float64, delay int) {
	i := s.partN & (len(s.parts) - 1)
	s.partN++
	s.parts[i] = particle{n, attributes.NoElement}
	s.After(s.fnParticle, i, delay)
}

func (s *Sim) paused() bool { return !s.anim.free && s.Chars[s.active].frozen > 0 }

func (s *Sim) tickAnim() {
	s.passedNor++
	if !s.paused() {
		s.passed++
	}
	if s.swapTo >= 0 && s.passed >= s.cfg.Settings.Delays.Swap {
		s.swap()
	}
	if f := s.anim.Queued; f != nil && s.passed >= s.anim.QueuedAt {
		s.anim.Queued = nil
		f()
	}
	if s.passed > s.anim.Length {
		if s.anim.OnRemoved != nil {
			s.anim.OnRemoved(action.Idle)
		}
		prev := s.animState
		s.changed(prev, action.Idle)
		s.animState = action.Idle
		s.started = s.F
		s.busy = false
	}
}

func (s *Sim) changed(prev, next action.AnimationState) {
	for _, f := range s.on.change {
		f(prev, next)
	}
}

func (s *Sim) swap() {
	prev := s.active
	s.active = s.swapTo
	s.swapTo = -1
	next := s.Chars[s.active]
	if s.dashCD > s.F {
		p := s.Chars[prev]
		p.dashCD, p.dashLock = s.dashCD-s.F, s.dashLock
	}
	s.dashCD = s.F + next.dashCD
	s.dashLock = next.dashLock
	next.dashCD = 0
	s.swapCD = swapCDFrames
	s.resetNormals()
	for _, f := range s.on.swap {
		f(prev, s.active)
	}
}

func (s *Sim) resetNormals() {
	for _, c := range s.Chars {
		if c.KeepsNormals == nil || !c.KeepsNormals() {
			c.NormalCounter = 0
		}
	}
}

// AdvanceNormal goes to the next normal attack.
func (c *Char) AdvanceNormal() {
	c.NormalCounter++
	if c.NormalCounter == c.NormalHits {
		c.NormalCounter = 0
	}
}

func (s *Sim) locked(a action.Action) bool {
	if !s.busy {
		return false
	}
	if s.anim.Normalized != nil && s.anim.Normalized(a) {
		return s.passedNor < s.animFrames(a)
	}
	return s.paused() || s.passed < s.animFrames(a)
}

func (s *Sim) animFrames(a action.Action) int {
	if s.anim.Fn != nil {
		return s.anim.Fn(a)
	}
	n := s.anim.Frames[a]
	if s.anim.AtkSpd != 0 {
		n = frames.AtkSpdAdjust(n, s.anim.AtkSpd)
	}
	return n
}

func (c *Char) stamCost(a action.Action) float64 {
	r := 0.0
	for _, f := range c.S.stamMods {
		r += f(a)
	}
	return max(1+r, 0) * c.baseStam(a)
}

func (c *Char) baseStam(a action.Action) float64 {
	if c.Stam != nil {
		if v := c.Stam(a); v >= 0 {
			return v
		}
	}
	switch a {
	case action.ActionCharge:
		switch c.Class {
		case info.WeaponClassSword:
			return 20
		case info.WeaponClassSpear:
			return 25
		case info.WeaponClassCatalyst:
			return 50
		}
	case action.ActionDash:
		return 18
	}
	return 0
}

func (s *Sim) canAct(char int, a action.Action, p Params) bool {
	if s.locked(a) {
		return false
	}
	c := s.Chars[s.active]
	if a == action.ActionSwap {
		if x := s.Chars[char]; x.Sealed && x != c {
			return x.SealBreaker != nil && s.canAct(s.active, action.ActionSkill, x.SealBreaker)
		}
		return (c.Blocked == nil || !c.Blocked(a)) && (char == s.active || s.swapCD == 0)
	}
	if c.ReadyWith != nil {
		if ready, known := c.ReadyWith(a, p); known {
			return ready
		}
	}
	if a == action.ActionCharge && c.NoStam != nil && c.NoStam(p) {
		return true
	}
	return c.ActionReady(a)
}

// wait is how many frames the action surely stays impossible if no task runs.
func (s *Sim) wait(a action.Action) int {
	if a == action.ActionCharge && s.lunar.dewEnd > s.F { // the dew may change its frames
		return 1
	}
	if s.busy {
		if s.anim.Normalized != nil && s.anim.Normalized(a) {
			if n := s.animFrames(a) - s.passedNor; n > 0 {
				return n
			}
		} else if n := s.animFrames(a) - s.passed; n > 0 {
			return n
		}
	}
	switch a {
	case action.ActionSwap:
		return max(s.swapCD, 1)
	case action.ActionSkill, action.ActionBurst:
		if c := s.Chars[s.active]; c.Alias != nil || c.Ready != nil || c.ReadyWith != nil || c.Blocked != nil {
			return 1 // it may depend on a status
		}
		return never
	}
	return 1
}

// do waits until the action is possible, starts it and waits until the next one can be queued.
// It returns false when the fight is over or the script made a mistake.
func (s *Sim) do(char int, a action.Action, p Params) bool {
	if s.err != nil { // of an expression since the last action
		return false
	}
	for {
		c := s.Chars[s.active]
		if a == action.ActionCharge && c.NormalCounter == 0 && !c.FreeCharge && (c.Class == info.WeaponClassSword || c.Class == info.WeaponClassSpear) {
			s.err = player.ErrInvalidChargeAction
			return false
		}
		if c.Invalid != nil {
			if s.err = c.Invalid(a); s.err != nil {
				return false
			}
		}
		if !s.canAct(char, a, p) {
			n := s.wait(a)
			if a == action.ActionSwap && s.Chars[char].Sealed {
				n = 1 // it depends on the skill of the active character
			}
			if s.step(n) {
				return false
			}
			continue
		}
		if s.delay == 0 {
			break
		}
		for s.delay > 0 {
			if s.Chars[s.active].frozen == 0 {
				if n := s.quiet(s.delay - 1); n > 0 {
					s.skip(n)
					s.delay -= n
				}
				s.delay--
			}
			if s.frame() {
				return false
			}
		}
	}
	if s.airborne != player.Grounded && a != action.ActionLowPlunge && a != action.ActionHighPlunge {
		s.err = player.ErrInvalidAirborneAction
		return false
	}
	if a == action.ActionSwap && char == s.active {
		return true
	}
	s.exec(char, a, p)
	if s.err != nil {
		return false
	}
	for s.busy && s.passed < s.anim.CanQueue {
		if s.step(s.anim.CanQueue - s.passed) {
			return false
		}
	}
	return true
}

var stateOf = [action.EndActionType]action.AnimationState{
	action.ActionAttack: action.NormalAttackState,
	action.ActionCharge: action.ChargeAttackState,
	action.ActionSkill:  action.SkillState,
	action.ActionBurst:  action.BurstState,
	action.ActionAim:    action.AimState,
	action.ActionDash:   action.DashState,
	action.ActionJump:   action.JumpState,
	action.ActionWalk:   action.WalkState,

	action.ActionLowPlunge:  action.PlungeAttackState,
	action.ActionHighPlunge: action.PlungeAttackState,
}

func (s *Sim) exec(char int, a action.Action, p Params) {
	c := s.Chars[s.active]
	var n Anim
	if a == action.ActionSwap {
		if x := s.Chars[char]; x.Sealed && x.SealBreaker != nil {
			s.exec(s.active, action.ActionSkill, x.SealBreaker)
			return
		}
		n = Anim{Frames: s.swapFr, Length: s.cfg.Settings.Delays.Swap, CanQueue: s.cfg.Settings.Delays.Swap, State: action.SwapState, free: true}
	} else {
		if a == action.ActionCharge {
			if c.NoStam != nil && c.NoStam(p) {
				s.useStam(0)
			} else {
				s.useStam(c.stamCost(a))
			}
		}
		for _, f := range s.on.use[a] {
			f()
		}
		n = c.act(a)(p)
		if a == action.ActionLowPlunge || a == action.ActionHighPlunge {
			s.airborne = player.Grounded
		}
		if s.err != nil {
			return
		}
	}
	if s.busy && s.anim.OnRemoved != nil {
		s.anim.OnRemoved(n.State)
	}
	if s.OnAct != nil {
		s.OnAct(s.active, a)
	}
	prev := s.animState
	s.anim = n
	s.busy = true
	s.started = s.F
	s.passed, s.passedNor = 0, 0
	s.swapTo = -1
	if a == action.ActionSwap {
		s.swapTo = char
	}
	s.changed(prev, n.State)
	s.animState = n.State
	s.last.char, s.last.action, s.last.params = s.active, a, p
	if a != action.ActionAttack {
		s.resetNormals()
	}
	for _, f := range s.on.exec {
		f(s.active, a)
	}
}

// Exec starts an action of the active character that no script asked for.
func (s *Sim) Exec(a action.Action, p Params) { s.exec(s.active, a, p) }

// ForceSwap is a swap that no script asked for; it does not wait for the cooldown.
func (s *Sim) ForceSwap(char int) {
	if s.airborne != player.Grounded || char == s.active {
		return
	}
	if x := s.Chars[char]; !x.Sealed || x.SealBreaker == nil {
		s.swapCD = 0
	}
	s.exec(char, action.ActionSwap, nil)
}

func (c *Char) act(a action.Action) func(Params) Anim {
	switch a {
	case action.ActionAttack:
		return c.Attack
	case action.ActionCharge:
		return c.Charge
	case action.ActionSkill:
		return c.Skill
	case action.ActionBurst:
		return c.Burst
	case action.ActionAim:
		return c.Aim
	case action.ActionDash:
		return c.Dash
	case action.ActionJump:
		return c.Jump
	case action.ActionLowPlunge:
		return c.LowPlunge
	case action.ActionHighPlunge:
		return c.HighPlunge
	case action.ActionWalk:
		return c.Walk
	}
	return nil
}

func (s *Sim) useStam(amt float64) {
	s.stam = max(s.stam-amt, 0)
	s.lastStam = s.F
}

// StartsNormal tells whether a normal attack starts right now: what buffs of attack speed ask
// StartingState of gcsim for.
func (s *Sim) StartsNormal() bool { return s.starting }

// NormalAnim is the animation of the current normal attack.
func (c *Char) NormalAnim(fr [][]int, canQueue int) Anim {
	f := fr[c.NormalCounter]
	return Anim{Frames: f, AtkSpd: c.AttackSpeed(), Length: f[action.InvalidAction], CanQueue: canQueue, State: action.NormalAttackState}
}

// AttackSpeed is for animations that ask for it again and again, as Frames of gcsim that read the stat themselves.
func (c *Char) AttackSpeed() float64 {
	c.S.starting = true
	v := c.Stat(attributes.AtkSpd)
	c.S.starting = false
	return v
}

// AbilAnim is any other one.
func AbilAnim(fr []int, canQueue int, st action.AnimationState) Anim {
	return Anim{Frames: fr, Length: fr[action.InvalidAction], CanQueue: canQueue, State: st}
}

// DashStam takes the stamina of a dash when a usual one would end.
func (c *Char) DashStam() { c.S.After(c.fnDash, 0, c.dashLen-1) }

// DashLength is how long a usual dash is.
func (c *Char) DashLength() int { return c.dashLen }

// DashStamIn takes the stamina of a dash after some frames.
func (c *Char) DashStamIn(frames int) { c.S.After(c.fnDash, 0, frames) }

// DashJump is when a jump can follow a dash.
func (c *Char) DashJump() int { return c.dashJump }

// DashCD starts the cooldown of a dash.
func (s *Sim) DashCD() {
	if s.dashCD > s.F {
		s.dashLock = true
		s.dashCD = s.F + 90
	} else {
		s.dashLock = false
		s.dashCD = s.F + 48
	}
}

var errGrounded = errors.New("a plunge can only be used while airborne")

func (c *Char) defaultMoves() {
	s := c.S
	girl := [...]int{info.BodyBoy: 2, info.BodyGirl: 4, info.BodyMale: 3, info.BodyLady: 3, info.BodyLoli: 4}[c.Ref.CharBody]
	length := [...]int{info.BodyBoy: 21, info.BodyGirl: 20, info.BodyMale: 19, info.BodyLady: 22, info.BodyLoli: 21}[c.Ref.CharBody]
	dash := frames.InitAbilSlice(length)
	dash[action.ActionJump] = girl
	c.dashLen, c.dashJump = length, girl
	c.fnDash = func(int) { s.useStam(c.stamCost(action.ActionDash)) }
	// on the ground a plunge is an error; scripts have one for when Xianyun is there, see Plunges
	c.LowPlunge = func(Params) Anim {
		s.Fail(errGrounded)
		return Anim{}
	}
	c.HighPlunge = c.LowPlunge
	c.Dash = func(Params) Anim {
		s.DashCD()
		c.DashStam()
		return AbilAnim(dash, girl, action.DashState)
	}
	low := 4
	if c.Class == info.WeaponClassSword || c.Class == info.WeaponClassSpear {
		low = 5
	}
	body := c.Ref.CharBody
	after := frames.InitAbilSlice([...]int{info.BodyBoy: 34, info.BodyGirl: 34, info.BodyMale: 37, info.BodyLady: 37, info.BodyLoli: 37}[body])
	plain := frames.InitAbilSlice([...]int{info.BodyBoy: 31, info.BodyGirl: 31, info.BodyMale: 28, info.BodyLady: 32, info.BodyLoli: 29}[body])
	c.Walk = func(p Params) Anim {
		n, ok := p["f"]
		if !ok {
			n = 1
		}
		return Anim{Fn: func(action.Action) int { return n }, Length: n, CanQueue: n, State: action.WalkState}
	}
	// Xianyun or a stellar vortex can throw a jumping character up, and then only a plunge is left
	high := c.jumpFrames
	maybe := func(f []int) func(action.Action) int {
		return func(a action.Action) int {
			if s.airborne == player.AirborneStellarSwirl && s.jumpMod>>c.Index&1 != 0 {
				return high(a)
			}
			return f[a]
		}
	}
	plainHigh, afterHigh := maybe(plain), maybe(after)
	c.Jump = func(Params) Anim {
		if s.lifts && c.Lifted() {
			s.airborne = player.AirborneXianyun
			return Anim{Fn: high, Length: 60, CanQueue: low, State: action.JumpState}
		}
		f := plain
		if s.last.action == action.ActionDash {
			f = after
		}
		if !s.stellarSwirl {
			return Anim{Frames: f, Length: 60, CanQueue: low, State: action.JumpState}
		}
		if s.StatusDuration(s.stK.thrown) > 0 {
			s.airborne = player.AirborneStellarSwirl
			s.StatusDelete(s.stK.thrown)
			return Anim{Fn: high, Length: 60, CanQueue: low, State: action.JumpState}
		}
		r := Anim{Fn: plainHigh, Length: 60, CanQueue: low, State: action.JumpState}
		if s.last.action == action.ActionDash {
			r.Fn = afterHigh
		}
		return r
	}
}

// normalEnergy gives energy on normal and charged attacks.
func (s *Sim) normalEnergy() {
	inc := [...]float64{info.WeaponClassSword: 0.05, info.WeaponClassClaymore: 0.10, info.WeaponClassSpear: 0.04, info.WeaponClassBow: 0.05, info.WeaponClassCatalyst: 0.10}
	reset := func() {
		for i, c := range s.Chars {
			s.naChance[i] = 0
			if c.Class == info.WeaponClassSword {
				s.naChance[i] = 0.10
			}
		}
	}
	reset()
	s.OnEnemyDamage(func(h *Hit) {
		if h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra || s.naICD > s.F {
			return
		}
		i := h.ActorIndex
		c := s.Chars[i]
		if s.Rand.Float64() > s.naChance[i] {
			s.naChance[i] += inc[c.Class]
			return
		}
		c.AddEnergy(1)
		s.naICD = s.F + 12
		s.naChance[i] = 0
		if c.Class == info.WeaponClassSword {
			s.naChance[i] = 0.10
		}
	})
	s.OnSwap(func(int, int) { reset() })
}
