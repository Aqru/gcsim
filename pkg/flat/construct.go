package flat

import (
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const maxConstructs = 3

type (
	// Site is a place for constructs, made while the team is built.
	Site struct {
		Pos    info.Point
		Around *Pattern // what a stele of Zhongli hits when it resonates with a construct here
	}
	// Construct is a geo construct. As in gcsim the key is the frame it was made in, which another one may share.
	Construct struct {
		Type        construct.GeoConstructType
		Key, Expiry int
		At          *Site
		Over        Fn // OnDestruct, gets the key
	}
)

func (s *Sim) NewSite(pos, dir info.Point) *Site {
	return &Site{pos, s.Pattern(combat.NewBoxHitOnTarget(info.CalcOffsetPoint(pos, info.Point{Y: -4}, dir), nil, 8, 8))}
}

// OnConstruct runs when somebody makes a construct.
func (s *Sim) OnConstruct(f func()) { s.on.built = append(s.on.built, f) }

// Build adds a construct. With refresh it takes the place of the last one of its type, and the oldest go if there are too many.
func (s *Sim) Build(x Construct, refresh bool) {
	old := -1
	for i := range s.built[:s.bound] {
		if refresh && s.built[i].Type == x.Type {
			old = i
		}
	}
	if old >= 0 {
		s.demolish(old)
	}
	s.built = append(s.built, x)
	copy(s.built[s.bound+1:], s.built[s.bound:]) // those without a limit come after it
	s.built[s.bound] = x
	s.bound++
	for s.bound > maxConstructs {
		s.demolish(0)
	}
	for _, f := range s.on.built {
		f()
	}
}

// BuildFree adds a construct that does not count for the limit.
func (s *Sim) BuildFree(x Construct) {
	s.built = append(s.built, x)
	for _, f := range s.on.built {
		f()
	}
}

func (s *Sim) demolish(i int) {
	x := s.built[i]
	if i < s.bound {
		s.bound--
	}
	s.built = append(s.built[:i], s.built[i+1:]...)
	if x.Over != nil {
		x.Over(x.Key)
	}
}

// Demolish takes away the constructs with the key and says whether there were any. It looks at those without a limit
// only if none of the others had it.
func (s *Sim) Demolish(key int) bool {
	ok := false
	for i := 0; i < len(s.built) && (i < s.bound || !ok); {
		if s.built[i].Key == key {
			s.demolish(i)
			ok = true
		} else {
			i++
		}
	}
	return ok
}

func (s *Sim) expireConstructs() {
	for i := 0; i < len(s.built); {
		if s.built[i].Expiry == s.F {
			s.demolish(i)
		} else {
			i++
		}
	}
}

// AllConstructs is how many there are with the moondrifts, which have no limit and are not among Constructs.
func (s *Sim) AllConstructs() int { return len(s.built) + s.Moondrifts() }

// Constructs are those that stand now, the oldest first, but those of BuildFree last. The slice is good until the next change.
func (s *Sim) Constructs() []Construct { return s.built }

func (s *Sim) CountConstructs(t construct.GeoConstructType) int {
	n := 0
	for i := range s.built {
		if s.built[i].Type == t {
			n++
		}
	}
	return n
}

// constructTime is how long the first of the type has left, for scripts.
func (s *Sim) constructTime(t construct.GeoConstructType) int {
	r := 0
	for i := range s.built {
		if x := &s.built[i]; x.Type == t && (r == 0 || x.Expiry-s.F < r) {
			r = max(x.Expiry-s.F, 0)
		}
	}
	return r
}
