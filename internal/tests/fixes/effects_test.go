package fixes

import (
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/effects"
)

// The blessings of theater_stacks.go, said in the words of pkg/effects, give the same fight.
func TestEffectsSayTheater(t *testing.T) {
	for _, x := range []struct {
		name, old, new, script string
		team                   []member
	}{
		{"superconduct", strings.Replace(linkage, ",theater_superconduct_stellar=15", "", 1),
			"fx1_on_superconduct=1,fx1_enemy=1,fx1_sec=12,fx1_stacks=6,fx1_res_cryo=5,fx1_res_electro=5,fx1_res_physical=10," +
				"fx1_dmg=12,fx1_to_cryo=1,fx1_to_electro=1,fx2_on_hit=1,fx2_of_cryo=1,fx2_of_electro=1,fx2_while=1,fx2_wait=30,fx2_adds=1",
			"fischl skill; kaeya swap, skill, attack:4, skill, attack:12;",
			[]member{{name: "fischl", weapon: "huntersbow"}, {name: "kaeya", weapon: "dullblade"}}},
		{"stormgale", storm,
			"fx1_on_swirl_electro=1,fx1_sec=6,fx1_stacks=3,fx1_wait=180,fx1_lag=1,fx1_react_swirl=80,fx1_dmg=20,fx1_to_burst=1",
			"fischl skill; sucrose swap, attack:16, burst, attack:4;",
			[]member{{name: "fischl", weapon: "huntersbow"}, {name: "sucrose", weapon: "apprenticesnotes"}}},
		{"frostsquall", squall + ",theater_frostsquall_res=10,theater_frostsquall_res_sec=5",
			"fx1_on_swirl_cryo=1,fx1_sec=6,fx1_stacks=3,fx1_lag=1,fx1_react_swirl=80,fx1_stat_cd=16," +
				"fx2_on_hit=1,fx2_while=1,fx2_enemy=1,fx2_sec=5,fx2_res_cryo=10,fx2_res_anemo=10,fx2_per=1",
			"kaeya skill; sucrose swap, attack:8; wait(480); sucrose attack;",
			[]member{{name: "kaeya", weapon: "dullblade"}, {name: "sucrose", weapon: "apprenticesnotes"}}},
	} {
		t.Run(x.name, func(t *testing.T) {
			plain, want, got := damages(t, x.team, "", x.script), damages(t, x.team, x.old, x.script), damages(t, x.team, x.new, x.script)
			if len(want) != len(got) {
				t.Fatalf("%v and %v hits", len(want), len(got))
			}
			changed := false
			for i := range want {
				if r := got[i].dmg / want[i].dmg; r < 1-1e-9 || r > 1+1e-9 {
					t.Errorf("hit %v, %v at %v: %v, want %v", i, want[i].Info.Abil, want[i].SourceFrame, got[i].dmg, want[i].dmg)
				}
				changed = changed || want[i].dmg != plain[i].dmg
			}
			if !changed {
				t.Error("the blessing changed nothing: the script does not test it")
			}
		})
	}
}

// A blow is its number times RES, whoever sets it off, and no more often than it may.
func TestEffectBlow(t *testing.T) {
	team := []member{{name: "fischl", weapon: "huntersbow"}, {name: "xiangling", weapon: "beginnersprotector"}}
	hits := damages(t, team, "fx1_on_overload=1,fx1_enemy=1,fx1_sec=12,fx1_stacks=4,fx1_res_pyro=5,fx1_res_electro=5,"+
		"fx2_on_hit=1,fx2_of_electro=1,fx2_while=1,fx2_wait=240,fx2_blow=10000,fx2_blow_pyro=1",
		"xiangling skill; fischl swap, skill, attack:20;")
	last, n := -1000, 0
	for _, h := range hits {
		if h.Info.Abil != effects.BlowName(1) {
			continue
		}
		n++
		if h.SourceFrame-last < 240 {
			t.Errorf("a blow %v frames after another", h.SourceFrame-last)
		}
		last = h.SourceFrame
		// 10% RES of the test enemy, and 5% off for each of 1 to 4 stacks
		ok := false
		for _, want := range []float64{9500, 10000, 10250, 10500} {
			ok = ok || h.dmg > want-1e-6 && h.dmg < want+1e-6
		}
		if h.Info.Element != attributes.Pyro || !ok {
			t.Errorf("%v of %v", h.dmg, h.Info.Element)
		}
	}
	if n < 2 {
		t.Errorf("%v blows", n)
	}
}

func TestEffectParams(t *testing.T) {
	for params, want := range map[string]string{
		"fx2_on_hit":               "no fx1",
		"fx1_on_sneeze":            "unknown param",
		"fx1_res_pyro":             "enemy=1",
		"fx1_on_hit fx1_while":     "not an effect before",
		"fx1_on_hit fx1_dmg":       "for no time",
		"fx1_blow":                 "listens to nothing",
		"fx1_on_hit fx1_after":     "not an effect before",
		"fx1_on_melt fx1_sec":      "",
		"theater_vaporize fx1_dmg": "",
	} {
		p := map[string]int{}
		for _, k := range strings.Fields(params) {
			p[k] = 1
		}
		_, err := effects.Parse(p)
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%v: %v, want %q", params, err, want)
		}
	}
}

// A Skill brings a stack and a hit takes it; two Pyro characters in the team add 2 × 16% to the blow, said in tenths.
func TestEffectTakes(t *testing.T) {
	team := []member{{name: "bennett", weapon: "dullblade"}, {name: "xiangling", weapon: "beginnersprotector"}}
	hits := damages(t, team, "fx1_on_skill=1,fx1_stacks=3,fx2_on_hit=1,fx2_while=1,fx2_takes=1,fx2_wait=30,fx2_blow=1000,fx2_blow_each=160,fx2_tenths=1,"+
		"fx2_each_pyro=1", "bennett skill, attack:10; xiangling swap, skill, attack:10;")
	n := 0
	for _, h := range hits {
		if h.Info.Abil == effects.BlowName(1) {
			n++
			if h.dmg < 1320-1e-6 || h.dmg > 1320+1e-6 {
				t.Errorf("%v, want 1320 without RES", h.dmg)
			}
		}
	}
	if n != 2 {
		t.Errorf("%v blows for two Skills", n)
	}
}
