package fixes

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	yielding = "theater_superconduct=5,theater_superconduct_phys=10,theater_superconduct_sec=12,theater_superconduct_stacks=6"
	linkage  = yielding + ",theater_superconduct_hits=1,theater_superconduct_wait=30,theater_superconduct_dmg=12,theater_superconduct_stellar=15"
	storm    = "theater_stormgale=80,theater_stormgale_sec=6,theater_stormgale_stacks=3,theater_stormgale_wait=180,theater_stormgale_burst=20"
	squall   = "theater_frostsquall=80,theater_frostsquall_sec=6,theater_frostsquall_stacks=3,theater_frostsquall_cd=16"
)

type landed struct {
	info.AttackEvent
	dmg float64
}

func damages(t *testing.T, team []member, params, script string) (out []landed) {
	t.Helper()
	team[0].params = params
	play(t, team, 1, 0.3, script, onFirstTick(event.OnEnemyDamage, func(args ...any) {
		out = append(out, landed{*args[1].(*info.AttackEvent), args[2].(float64)})
	}))
	return out
}

// stacksAt is the number of stacks of 12% a hit had.
func stacksAt(h landed) int { return int(math.Round(h.Snapshot.Stats[attributes.DmgP] / 0.12)) }

func TestTheaterSuperconduct(t *testing.T) {
	team := []member{{name: "fischl", weapon: "huntersbow"}, {name: "kaeya", weapon: "dullblade"}}
	const script = "fischl skill; kaeya swap, skill, attack:4, skill, attack:12;"
	plain, origin, linked := damages(t, team, "", script), damages(t, team, yielding, script), damages(t, team, linkage, script)
	if len(plain) != len(origin) || len(plain) != len(linked) {
		t.Fatalf("%v, %v and %v hits: a blessing must not change them", len(plain), len(origin), len(linked))
	}
	raised, most := 0, 0
	for i, h := range origin {
		r := h.dmg / plain[i].dmg
		if r > 1+1e-9 {
			raised++
		}
		// 10% RES: 6 stacks leave −20% of Cryo and Electro and −50% of Physical
		if ele := h.Info.Element; (ele == attributes.Cryo || ele == attributes.Electro) && r > 1.1/0.9+1e-9 {
			t.Errorf("%v: ×%v by RES, more than 6 stacks give", h.Info.Abil, r)
		}
		if h.Snapshot.Stats[attributes.DmgP] != plain[i].Snapshot.Stats[attributes.DmgP] {
			t.Errorf("%v: the Origin gives a DMG bonus", h.Info.Abil)
		}
	}
	if raised == 0 {
		t.Error("no hit is stronger with the Origin")
	}
	for _, h := range linked {
		n := stacksAt(h)
		if h.Info.Element == attributes.Physical && n != 0 {
			t.Errorf("%v: a DMG bonus for Physical", h.Info.Abil)
		}
		most = max(most, n)
	}
	if most != 6 {
		t.Errorf("%v stacks at most, want 6", most)
	}
}

func TestTheaterStormgale(t *testing.T) {
	team := []member{{name: "fischl", weapon: "huntersbow"}, {name: "sucrose", weapon: "apprenticesnotes"}}
	const script = "fischl skill; sucrose swap, attack:16;"
	plain, blessed := damages(t, team, "", script), damages(t, team, storm, script)
	if len(plain) != len(blessed) {
		t.Fatalf("%v and %v hits", len(plain), len(blessed))
	}
	var got []int
	first := 0
	for i, h := range blessed {
		if h.Info.Abil != plain[i].Info.Abil {
			t.Fatalf("hit %v: %v and %v", i, h.Info.Abil, plain[i].Info.Abil)
		}
		if h.Info.AttackTag.IsReaction() && h.Info.Element == attributes.Electro {
			n := int(math.Round((h.dmg/plain[i].dmg - 1) / 0.8)) // no EM, so the bonus stands next to a 1
			if len(got) == 0 {
				first = h.SourceFrame
			}
			if h.SourceFrame-first < 180 && n > 1 {
				t.Errorf("%v stacks %v frames after the first Swirl", n, h.SourceFrame-first)
			}
			got = append(got, n)
		}
	}
	if len(got) < 3 || got[0] != 0 || got[len(got)-1] < 2 {
		t.Errorf("stacks at the Swirls: %v, want from 0 to 2 at least", got)
	}
}

// The CRIT DMG of Frostsquall is there while its stacks are.
func TestTheaterFrostsquall(t *testing.T) {
	team := []member{{name: "kaeya", weapon: "dullblade"}, {name: "sucrose", weapon: "apprenticesnotes"}}
	const script = "kaeya skill; sucrose swap, attack:8; wait(480); sucrose attack;"
	cds := func(params string) (out []float64) {
		for _, h := range damages(t, team, params, script) {
			if !h.Info.AttackTag.IsReaction() {
				out = append(out, h.Snapshot.Stats[attributes.CD])
			}
		}
		return out
	}
	plain, blessed := cds(""), cds(squall)
	top, last := 0.0, 0.0
	for i := range blessed {
		last = blessed[i] - plain[i]
		top = max(top, last)
	}
	if top < 0.16-1e-6 || math.Abs(top/0.16-math.Round(top/0.16)) > 1e-6 || top > 0.48+1e-6 {
		t.Errorf("CRIT DMG of the stacks: %v, want one to three times 0.16", top)
	}
	if last != 0 {
		t.Errorf("CRIT DMG of the last hit, 8 s after the Swirls: %v", last)
	}
}
