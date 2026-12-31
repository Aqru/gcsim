package fixes

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

const (
	kleeCAMult = 2.8325 // Charged Attack at talent level 10
)

// klee and one more Hexerei character, so that Hexerei: Secret Rite is active
func kleeRite(cons int) []member {
	return []member{{name: "klee", weapon: "apprenticesnotes", cons: cons}, {name: "albedo", weapon: "dullblade"}}
}

// upgraded klee without a second Hexerei character
func kleeAlone(cons int) []member {
	return []member{{name: "klee", weapon: "apprenticesnotes", cons: cons}, {name: "bennett", weapon: "dullblade"}}
}

// klee before Witch's Homework; the party still has two Hexerei characters
func kleeOld(cons int) []member {
	return []member{
		{name: "klee", weapon: "apprenticesnotes", cons: cons, params: "hexerei=0"},
		{name: "albedo", weapon: "dullblade"},
		{name: "fischl", weapon: "huntersbow"},
	}
}

func kleeOf(c *core.Core) *character.CharWrapper {
	x, _ := c.Player.ByKey(keys.Klee)
	return x
}

func isBoom(h info.AttackEvent) bool { return h.Snapshot.Stats[attributes.DmgP] > 0.49 }

func booms(hits []info.AttackEvent) int {
	n := 0
	for i := range hits {
		if isBoom(hits[i]) {
			n++
		}
	}
	return n
}

func TestKleeCastSparks(t *testing.T) {
	// no hit can grant a spark: the skill has no bounces or mines, and the burst grants none
	const three = "klee skill[bounce=0,mine=0], skill[bounce=0,mine=0], burst, charge, charge, charge, charge;"
	for _, x := range []struct {
		name   string
		team   []member
		script string
		want   int
	}{
		{"skill", kleeAlone(0), "klee skill[bounce=0,mine=0], charge, charge;", 1},
		{"canceled skill", kleeAlone(0), "klee skill[bounce=0,mine=0,release=0], burst, charge, charge;", 1},
		{"burst", kleeAlone(0), "klee burst, charge, charge;", 1},
		{"skill, skill and burst", kleeAlone(0), three, 3},
		{"before homework", kleeOld(0), three, 0},
	} {
		r := play(t, x.team, 1, 0.3, x.script, nil)
		if got := booms(r.named("Charge")); got != x.want {
			t.Errorf("%v: %v Boom-Boom Strikes, want %v", x.name, got, x.want)
		}
	}
}

func TestKleeSparksFromHits(t *testing.T) {
	// many hits, one charge every few seconds: more than 3 sparks can't pile up, old Klee holds one
	const script = "klee attack:25, charge, charge, charge, charge;"
	for _, x := range []struct {
		name string
		team []member
		want int
	}{{"upgraded", kleeAlone(0), 3}, {"before homework", kleeOld(0), 1}} {
		r := play(t, x.team, 1, 0.3, script, nil)
		if got := booms(r.named("Charge")); got != x.want {
			t.Errorf("%v: %v Boom-Boom Strikes, want %v", x.name, got, x.want)
		}
	}
}

func TestKleeSparksShareOneTimer(t *testing.T) {
	// the second spark comes 20s after the first one and keeps both for another 30s
	r := play(t, kleeAlone(0), 1, 0.3, "klee skill[bounce=0,mine=0]; wait(1120); klee skill[bounce=0,mine=0]; wait(400);", nil)
	if d := kleeOf(r.c).StatusDuration("a1-spark"); d < 1000 {
		t.Errorf("sparks last another %v frames, want the timer of the second spark", d)
	}
}

func TestKleeSparkStrikeUsesNoStamina(t *testing.T) {
	for _, x := range []struct {
		script string
		want   float64
	}{
		{"klee skill[bounce=0,mine=0], charge;", 0},
		{"klee charge;", 50},
	} {
		low := 240.0
		play(t, kleeAlone(0), 1, 0.3, x.script, func(c *core.Core) { low = min(low, c.Player.Stam) })
		if used := 240 - low; math.Abs(used-x.want) > 1 {
			t.Errorf("%v uses %v stamina, want %v", x.script, used, x.want)
		}
	}
}

func TestKleeBoomBadges(t *testing.T) {
	// the first charge spends the spark of the last cast
	const (
		skill = "klee skill[bounce=1,mine=0]"
		burst = "klee burst; wait(120); klee "
	)
	for _, x := range []struct {
		name   string
		team   []member
		script string
		want   float64
	}{
		{"none", kleeRite(0), "klee skill[bounce=0,mine=0], charge;", 1},
		{"skill", kleeRite(0), skill + "; wait(60); klee charge;", 1.15},
		{"mine", kleeRite(0), "klee skill[bounce=0,mine=1]; wait(240); klee charge;", 1.15},
		{"burst", kleeRite(0), burst + "charge;", 1.15},
		{"normal and skill", kleeRite(0), skill + ", attack:2; wait(30); klee charge;", 1.3},
		{"all", kleeRite(0), skill + ", burst, attack; wait(120); klee charge;", 1.5},
		{"repeated skill", kleeRite(0), "klee skill[bounce=3,mine=4]; wait(260); klee charge;", 1.15},
		{"normal expired", kleeRite(0), "klee attack; wait(1190); klee skill[bounce=1,mine=0]; wait(60); klee charge;", 1.15},
		{"no Secret Rite", kleeAlone(0), skill + ", burst, attack; wait(120); klee charge;", 1},
		{"before homework", kleeOld(0), "klee skill[bounce=3,mine=8], burst, attack:3; wait(120); klee charge;", 1},
	} {
		r := play(t, x.team, 1, 0.3, x.script, nil)
		h := r.named("Charge")
		if len(h) != 1 {
			t.Fatalf("%v: %v charged attacks", x.name, len(h))
		}
		if got := h[0].Info.Mult / kleeCAMult; math.Abs(got-x.want) > 0.001 {
			t.Errorf("%v: %v of the original DMG, want %v", x.name, got, x.want)
		}
	}
}

func TestKleeChargeWithoutSparkHasNoBadgeBonus(t *testing.T) {
	r := play(t, kleeRite(0), 1, 0.3, "klee skill[bounce=0,mine=1]; wait(240); klee charge, charge, charge, charge;", nil)
	h := r.named("Charge")
	if n := booms(h); n == 0 || n == len(h) {
		t.Fatalf("%v of %v charged attacks used a spark", n, len(h))
	}
	for _, x := range h {
		if got := x.Info.Mult > kleeCAMult*1.01; got != isBoom(x) {
			t.Errorf("badge bonus %v, spark %v", got, isBoom(x))
		}
	}
}

func normals(r run) string {
	var out []string
	for i := range r.hits {
		if n, ok := strings.CutPrefix(r.hits[i].Info.Abil, "Normal "); ok {
			out = append(out, n)
		}
	}
	return strings.Join(out, "")
}

func TestKleeSequenceDuringBurst(t *testing.T) {
	const (
		inBurst = "klee burst, attack, charge, attack, dash, attack, charge, attack;"
		atEnd   = "klee burst; wait(500); klee attack, charge; wait(300); klee attack;"
	)
	for _, x := range []struct {
		name   string
		team   []member
		script string
		want   string
	}{
		{"Secret Rite", kleeRite(0), inBurst, "0120"},
		{"no Secret Rite", kleeAlone(0), inBurst, "0000"},
		{"before homework", kleeOld(0), inBurst, "0000"},
		{"without the burst", kleeRite(0), "klee attack, charge, attack;", "00"},
		{"started before the burst", kleeRite(0), "klee attack:2, burst, attack;", "010"},
		{"after the burst", kleeRite(0), atEnd, "00"},
		{"after leaving the field", kleeRite(0), "klee burst, attack; albedo attack; wait(60); klee attack;", "00"},
	} {
		r := play(t, x.team, 1, 0.3, x.script, nil)
		var kleeHits run
		for _, h := range r.hits {
			if h.Info.ActorIndex == 0 {
				kleeHits.hits = append(kleeHits.hits, h)
			}
		}
		if got := normals(kleeHits); got != x.want {
			t.Errorf("%v: normal attacks %v, want %v", x.name, got, x.want)
		}
	}
}

func TestKleeThirdAttackFiresBoomBoomStrike(t *testing.T) {
	for _, x := range []struct {
		name   string
		team   []member
		script string
		want   int
	}{
		{"Secret Rite", kleeRite(0), "klee burst, attack:3;", 1},
		{"needs a spark", kleeRite(0), "klee burst, charge, attack:3;", -1},
		{"needs the burst", kleeRite(0), "klee skill[bounce=0,mine=0], attack:3;", 0},
		{"no Secret Rite", kleeAlone(0), "klee burst, attack:3;", 0},
		{"before homework", kleeOld(0), "klee burst, attack:6;", 0},
	} {
		r := play(t, x.team, 1, 0.3, x.script, nil)
		h := r.named("Boom-Boom Strike")
		if x.want < 0 {
			// normal hits may grant one spark by chance, never two
			if len(h) > 1 {
				t.Errorf("%v: %v strikes", x.name, len(h))
			}
			continue
		}
		if len(h) != x.want {
			t.Errorf("%v: %v strikes, want %v", x.name, len(h), x.want)
			continue
		}
		if x.want == 0 {
			continue
		}
		// badges of the normal attack and of the burst
		if got := h[0].Info.Mult / kleeCAMult; !isBoom(h[0]) || math.Abs(got-1.3) > 0.001 && math.Abs(got-1.15) > 0.001 {
			t.Errorf("%v: spark bonus %v, %v of the original DMG", x.name, isBoom(h[0]), got)
		}
	}
}

func TestKleeConstellations(t *testing.T) {
	t.Run("C1 ATK", func(t *testing.T) {
		for _, x := range []struct {
			name string
			team []member
			want bool
		}{{"upgraded", kleeAlone(1), true}, {"C0", kleeAlone(0), false}, {"before homework", kleeOld(1), false}} {
			seen := false
			r := play(t, x.team, 1, 0.3, "klee attack:40;", func(c *core.Core) {
				if kleeOf(c).StatModIsActive("klee-c1-atk") {
					seen = true
				}
			})
			sparks := len(r.named("Sparks'n'Splash (C1)"))
			if seen != x.want || (sparks > 0) != (x.team[0].cons > 0) {
				t.Errorf("%v: ATK bonus %v, want %v; %v C1 hits", x.name, seen, x.want, sparks)
			}
		}
	})

	t.Run("C2 DEF", func(t *testing.T) {
		for _, x := range []struct {
			name   string
			team   []member
			params string
			want   bool
		}{
			{"bounce", kleeAlone(2), "bounce=1,mine=0", true},
			{"bounce before homework", kleeOld(2), "bounce=1,mine=0", false},
			{"mine", kleeAlone(2), "bounce=0,mine=1", true},
			{"mine before homework", kleeOld(2), "bounce=0,mine=1", true},
			{"C1", kleeAlone(1), "bounce=1,mine=1", false},
		} {
			seen := false
			play(t, x.team, 1, 0.3, fmt.Sprintf("klee skill[%v]; wait(260);", x.params), func(c *core.Core) {
				if c.Combat.Enemy(0).(*enemy.Enemy).DefModIsActive("kleec2") {
					seen = true
				}
			})
			if seen != x.want {
				t.Errorf("%v: DEF reduction %v, want %v", x.name, seen, x.want)
			}
		}
	})

	t.Run("C4 explosion", func(t *testing.T) {
		const (
			stay  = "klee burst; wait(700);"
			leave = "klee burst; wait(200); albedo attack; wait(700);"
		)
		for _, x := range []struct {
			name   string
			team   []member
			script string
			n      int
			bonus  bool
		}{
			{"burst ends", kleeAlone(4), stay, 1, true},
			{"leaves", kleeRite(4), leave, 1, false},
			{"before homework, burst ends", kleeOld(4), stay, 0, false},
			{"before homework, leaves", kleeOld(4), leave, 1, false},
			{"C3", kleeAlone(3), stay, 0, false},
		} {
			r := play(t, x.team, 1, 0.3, x.script, nil)
			h := r.named("Sparkly Explosion (C4)")
			if len(h) != x.n {
				t.Errorf("%v: %v explosions, want %v", x.name, len(h), x.n)
				continue
			}
			if x.n > 0 && (h[0].Snapshot.Stats[attributes.DmgP] > 0.99) != x.bonus {
				t.Errorf("%v: on-field bonus is not %v", x.name, x.bonus)
			}
		}
	})

	t.Run("C6 Pyro DMG", func(t *testing.T) {
		for _, x := range []struct {
			name string
			team []member
			want float64
		}{{"upgraded", kleeAlone(6), 0.5}, {"before homework", kleeOld(6), 0.1}} {
			play(t, x.team, 1, 0.3, "klee burst;", func(c *core.Core) {
				if c.F != 200 {
					return
				}
				// 0.288 is Klee's own ascension bonus
				for i, want := range []float64{x.want + 0.288, 0.1} {
					if got := c.Player.ByIndex(i).Stat(attributes.PyroP); math.Abs(got-want) > 0.001 {
						t.Errorf("%v: character %v has %v Pyro DMG Bonus, want %v", x.name, i, got, want)
					}
				}
			})
		}
	})
}

// C6 keeps a used spark in half of the cases, and the first two hits of the sequence fire a strike in 40% of them.
func TestKleeC6Sparks(t *testing.T) {
	const charges = "klee skill[bounce=0,mine=0], skill[bounce=0,mine=0], charge, charge, charge, charge, charge, charge, charge, charge;"
	const script = "while 1 { klee burst, attack:15, charge; wait(10); }"
	count := func(team []member) (int, int) {
		r := play(t, team, 1, 0.3, script, nil)
		return len(r.named("Boom-Boom Strike (Normal 0)")) + len(r.named("Boom-Boom Strike (Normal 1)")), len(r.named("Boom-Boom Strike (Normal 2)"))
	}
	if first, third := count(kleeRite(6)); first == 0 || third == 0 {
		t.Errorf("C6: %v strikes on the first two hits, %v on the third", first, third)
	}
	if first, _ := count(kleeRite(5)); first != 0 {
		t.Errorf("C5: %v strikes on the first two hits", first)
	}
	if first, third := count(kleeAlone(6)); first+third != 0 {
		t.Errorf("no Secret Rite: %v strikes", first+third)
	}
	for _, x := range []struct {
		name string
		team []member
		kept bool
	}{{"C6", kleeRite(6), true}, {"C5", kleeRite(5), false}, {"no Secret Rite", kleeAlone(6), false}} {
		if n := booms(play(t, x.team, 1, 0.3, charges, nil).named("Charge")); (n > 2) != x.kept || n < 2 {
			t.Errorf("%v: two sparks gave %v Boom-Boom Strikes", x.name, n)
		}
	}
}
