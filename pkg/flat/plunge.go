package flat

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player"
)

type (
	// AirPlunge is the plunge after a jump that Xianyun has made higher; it is much the same for everybody.
	AirPlunge struct {
		Low, High Fall
		// Touch is the multiplier of the hit on the way down, at TouchAt frames and TouchY meters ahead
		Touch   float64
		TouchAt int
		TouchY  float64
		AtFeet  bool              // the landing is at the feet, not a meter ahead, as for all catalysts
		Edit    func(ai *Info)    // of all three hits, while the team is built
		Change  func(ai *Info) CB // of a copy, in the fight; the hit on the way down has no Durability
	}
	Fall struct {
		Frames              []int
		Hitmark, CanQueue   int
		Radius, Poise, Mult float64
	}
)

// Plunges makes a low and a high plunge that end the fight with an error on the ground.
func (c *Char) Plunges(x AirPlunge) (low, high func(Params) Anim) {
	s := c.S
	c.Flies, c.falls = true, true
	ai := Info{
		ActorIndex: c.Index,
		AttackTag:  attacks.AttackTagPlunge,
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Physical,
		Durability: 25,
	}
	touch := ai
	touch.Abil, touch.StrikeType, touch.Durability, touch.Mult = "Plunge Collision", attacks.StrikeTypeSlash, 0, x.Touch
	off, r := any(info.Point{Y: 1}), 1.0
	if c.Class == info.WeaponClassCatalyst {
		ai.StrikeType, touch.StrikeType = attacks.StrikeTypeDefault, attacks.StrikeTypeDefault
		ai.Element, touch.Element = c.Base.Element, c.Base.Element
		off, r = nil, 1.5
	}
	if x.AtFeet {
		off = nil
	}
	circle := func(off any, r float64) *Pattern {
		if p, ok := off.(info.Point); ok {
			return s.Pattern(combat.NewCircleHitOnTarget(s.Player(), p, r))
		}
		return s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, r))
	}
	touch.At = circle(info.Point{Y: x.TouchY}, r)
	if x.TouchY == 0 {
		touch.At = circle(nil, r)
	}
	edit := func(ai *Info) *Info {
		if x.Edit != nil {
			x.Edit(ai)
		}
		return ai
	}
	edit(&touch)
	land := func(name string, f Fall) func(Params) Anim {
		ai := ai
		ai.Abil, ai.PoiseDMG, ai.Mult, ai.At = name, f.Poise, f.Mult, circle(off, f.Radius)
		edit(&ai)
		return func(p Params) Anim {
			if s.airborne != player.AirborneXianyun {
				s.Fail(errGrounded)
				return Anim{}
			}
			if x.Change == nil {
				if p["collision"] > 0 {
					s.QueueAttack(&touch, x.TouchAt, x.TouchAt)
				}
				s.QueueAttack(&ai, f.Hitmark, f.Hitmark)
			} else {
				if p["collision"] > 0 {
					t := touch
					s.QueueAttack(&t, x.TouchAt, x.TouchAt, x.Change(&t))
				}
				a := ai
				s.QueueAttack(&a, f.Hitmark, f.Hitmark, x.Change(&a))
			}
			return AbilAnim(f.Frames, f.CanQueue, action.PlungeAttackState)
		}
	}
	return land("Low Plunge", x.Low), land("High Plunge", x.High)
}

// Lifts says that somebody may lift the team, as Xianyun does; while the team is built.
func (s *Sim) Lifts() { s.lifts = true }

// Lift makes the jumps of everybody higher for a while, Unlift ends it.
func (s *Sim) Lift(dur int) {
	for _, c := range s.Chars {
		c.AddStatus(s.lifted, dur, false)
	}
}

func (s *Sim) Unlift() {
	for _, c := range s.Chars {
		c.DeleteStatus(s.lifted)
	}
}

func (c *Char) Lifted() bool { return c.StatusIsActive(c.S.lifted) }

// jumpFrames of a jump after which only a plunge is left.
func (c *Char) jumpFrames(a action.Action) int {
	low := 4
	if c.Class == info.WeaponClassSword || c.Class == info.WeaponClassSpear {
		low = 5
	}
	switch a {
	case action.ActionLowPlunge:
		return low
	case action.ActionHighPlunge:
		return low + 4
	}
	return 60
}

// Lands says that a plunge now is one after a jump that Xianyun has made higher.
func (c *Char) Lands() bool { return c.S.airborne == player.AirborneXianyun }
