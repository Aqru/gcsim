package fixes

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	shieldWave = "abyss_shock=36171,abyss_shock_stacks=1,abyss_shock_cd=180,abyss_shock_gap=0,abyss_shock_on_shielded=1"
	swirlBonus = "abyss_swirl=75,abyss_swirl_dur=240"
)

func waves(r run) []info.AttackEvent { return r.named("Abyss Blessing Shockwave") }

func TestAbyssShockwaveUnderShield(t *testing.T) {
	team := []member{{name: "zhongli", weapon: "beginnersprotector", params: shieldWave}, {name: "fischl", weapon: "huntersbow"}}
	r := play(t, team, 1, 0.3, "zhongli skill[hold=1]; fischl swap, attack:25;", nil)
	got := waves(r)
	if len(got) < 3 {
		t.Fatalf("%v waves under a shield, want several", len(got))
	}
	for i, w := range got {
		if w.Info.FlatDmg != 36171 {
			t.Errorf("wave %v: %v damage", i, w.Info.FlatDmg)
		}
		if i > 0 && w.SourceFrame-got[i-1].SourceFrame < 180 {
			t.Errorf("wave %v comes %v frames after the last one, want 180 at least", i, w.SourceFrame-got[i-1].SourceFrame)
		}
	}
	if n := len(waves(play(t, team, 1, 0.3, "fischl swap, attack:25;", nil))); n != 0 {
		t.Errorf("%v waves without a shield", n)
	}
	// Oz hits for the whole time, but Fischl is off the field, and Zhongli behind his shield does nothing.
	off := play(t, []member{{name: "fischl", weapon: "huntersbow", params: shieldWave}, {name: "zhongli", weapon: "beginnersprotector"}}, 1, 0.3,
		"fischl skill; wait(300); zhongli swap; wait(300);", nil)
	if len(off.named("Oz")) == 0 {
		t.Fatal("Oz never hit")
	}
	if n := len(waves(off)); n != 0 {
		t.Errorf("%v waves without a shield, from Oz", n)
	}
}

func TestAbyssSwirlBonus(t *testing.T) {
	bonus := func(c *core.Core, char int, s attributes.Stat) float64 { return c.Player.Chars()[char].Stat(s) }
	team := func(params string) []member {
		return []member{{name: "bennett", weapon: "dullblade", params: params}, {name: "sucrose", weapon: "apprenticesnotes"}}
	}
	type seen struct{ pyro, anemo, hydro, other float64 }
	frames := func(params string) (on int, top seen) {
		play(t, team(params), 1, 0.3, "bennett skill; sucrose swap, attack:1; bennett swap; wait(400);", func(c *core.Core) {
			now := seen{bonus(c, 1, attributes.PyroP), bonus(c, 1, attributes.AnemoP), bonus(c, 1, attributes.HydroP), bonus(c, 0, attributes.PyroP)}
			if now.pyro > 0.7 {
				on++
			}
			top = seen{max(top.pyro, now.pyro), max(top.anemo, now.anemo), max(top.hydro, now.hydro), max(top.other, now.other)}
		})
		return on, top
	}
	_, before := frames("")
	on, after := frames(swirlBonus)
	for name, d := range map[string][2]float64{
		"pyro": {after.pyro - before.pyro, 0.75}, "anemo": {after.anemo - before.anemo, 0.75},
		"hydro": {after.hydro - before.hydro, 0}, "pyro of the other": {after.other - before.other, 0},
	} {
		if math.Abs(d[0]-d[1]) > 1e-6 {
			t.Errorf("%v: +%v, want +%v", name, d[0], d[1])
		}
	}
	// She leaves the field at once and keeps it.
	if on < 238 || on > 241 {
		t.Errorf("the bonus lasts %v frames, want 240", on)
	}
}

// Somebody off the field swirls: nothing.
func TestAbyssSwirlOnlyByTheActive(t *testing.T) {
	top, swirls := 0.0, 0
	r := play(t, []member{{name: "sucrose", weapon: "apprenticesnotes", params: swirlBonus}, {name: "bennett", weapon: "dullblade"}}, 1, 0.3,
		"sucrose burst; bennett swap, skill; wait(300);", func(c *core.Core) {
			for i := range c.Player.Chars() {
				top = max(top, c.Player.Chars()[i].Stat(attributes.AnemoP))
			}
		})
	for _, h := range r.named("swirl-pyro") {
		if h.Info.ActorIndex == 0 {
			swirls++
		}
	}
	if swirls == 0 {
		t.Fatal("no swirl from off the field")
	}
	// Her own ascension gives 24%.
	if top > 0.7 {
		t.Errorf("Anemo DMG bonus %v", top)
	}
}

func TestSuperconductBonus(t *testing.T) {
	hit := func(params string) float64 {
		h := play(t, []member{{name: "fischl", weapon: "huntersbow"}, {name: "kaeya", weapon: "dullblade", params: params}}, 1, 0.3,
			"fischl skill; kaeya swap, skill; wait(60);", nil).named("superconduct")
		if len(h) == 0 {
			t.Fatal("no superconduct")
		}
		return h[0].Info.FlatDmg
	}
	if got := hit("react_superconduct=200") / hit(""); math.Abs(got-3) > 1e-6 {
		t.Errorf("×%v, want ×3", got)
	}
}
