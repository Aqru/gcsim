package flat

import (
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	dropletLife = 878
	// MaxDroplets is how many of one kind there can be, a new one takes the place of the oldest.
	MaxDroplets = 12
)

type droplet struct {
	pos  info.Point
	over int
	kind info.GadgetTyp
}

// AddDroplet leaves a sourcewater droplet near the player. Who picks them up does not ask whose they are.
// Only for tasks, which run after gadgets tick.
func (s *Sim) AddDroplet(kind info.GadgetTyp, off info.Point, from, to float64) {
	p := s.Player()
	pos := info.CalcRandomPointFromCenter(info.CalcOffsetPoint(p.Pos(), off, p.Direction()), from, to, s.Rand)
	n, same, first := 0, 0, -1
	most, life := MaxDroplets, dropletLife
	if kind == info.GadgetTypSourcewaterDropletHydroTrav { // gcsim adds each of these twice, and so it counts and ages twice
		most, life = most/2, life/2
	}
	for _, d := range s.droplets[:s.dropletN] {
		if d.over <= s.F {
			continue
		}
		if d.kind == kind {
			if same == 0 {
				first = n
			}
			same++
		}
		s.droplets[n] = d
		n++
	}
	if same == most {
		copy(s.droplets[first:n], s.droplets[first+1:n])
		n--
	}
	s.droplets[n] = droplet{pos, s.F + life, kind}
	s.dropletN = n + 1
}

// Droplets adds to at the numbers of the droplets in the area. They hold until the next AddDroplet.
// One of the hydro Traveler is there twice, and whoever takes both gets paid for both.
func (s *Sim) Droplets(at []int, in func(info.Point) bool) []int {
	for i := range s.dropletN {
		if d := &s.droplets[i]; d.over > s.F && in(d.pos) {
			at = append(at, i)
			if d.kind == info.GadgetTypSourcewaterDropletHydroTrav {
				at = append(at, i)
			}
		}
	}
	return at
}

// TakeDroplet removes the droplet.
func (s *Sim) TakeDroplet(i int) { s.droplets[i].over = 0 }

// DropletsInReach is the area from which Neuvillette and Sigewinne collect.
func (s *Sim) DropletsInReach() func(info.Point) bool {
	segment := combat.NewCircleHitOnTargetFanAngle(s.Player(), nil, 14, 80).Shape
	rect := combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -7}, 8, 18).Shape
	return func(p info.Point) bool { return rect.PointInShape(p) || segment.PointInShape(p) }
}
