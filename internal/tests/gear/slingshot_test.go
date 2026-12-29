package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// Yoimiya's C6 arrow hits 15 frames after its release, inside the 0.3s window.
func TestSlingshotYoimiyaC6Arrow(t *testing.T) {
	r := play(t, []member{{name: "yoimiya", cons: 6, weapon: "slingshot"}}, "yoimiya skill, attack:15;", opts{})
	hits := r.named("Kindling (C6)")
	if len(hits) == 0 {
		t.Fatal("no C6 arrows")
	}
	for _, h := range hits {
		if got := h.Snapshot.Stats[attributes.DmgP]; math.Abs(got-0.36) > 1e-9 {
			t.Errorf("%v: DMG%% %v, want 0.36", h.Info.Abil, got)
		}
	}
}

// Tartaglia's arrows get the bonus, no hit of his melee string does.
func TestSlingshotTartagliaMelee(t *testing.T) {
	for script, want := range map[string]float64{
		"tartaglia attack:3;":        0.36,
		"tartaglia skill, attack:6;": 0,
	} {
		r := play(t, []member{{name: "tartaglia", weapon: "slingshot"}}, script, opts{})
		hits := r.named("Normal")
		if len(hits) == 0 {
			t.Fatalf("%v: no normal attacks", script)
		}
		for _, h := range hits {
			if got := h.Snapshot.Stats[attributes.DmgP]; math.Abs(got-want) > 1e-9 {
				t.Errorf("%v: %v (%v) DMG%% %v, want %v", script, h.Info.Abil, h.Info.StrikeType, got, want)
			}
		}
	}
}

// Every C6 arrow has the skill multiplier: none is released after the skill ends.
func TestYoimiyaC6ArrowNeedsSkill(t *testing.T) {
	r := play(t, []member{{name: "yoimiya", cons: 6, weapon: "slingshot"}}, "while 1 { yoimiya skill; yoimiya attack:20; }", opts{seconds: 200})
	hits := map[string]float64{}
	n := 0
	for _, h := range r.named("Kindling (C6)") {
		n++
		if first, ok := hits[h.Info.Abil]; !ok {
			hits[h.Info.Abil] = h.Info.Mult
		} else if math.Abs(first-h.Info.Mult) > 1e-9 {
			t.Errorf("frame %v, %v: multiplier %v, want %v", h.SourceFrame, h.Info.Abil, h.Info.Mult, first)
		}
	}
	if n < 20 {
		t.Errorf("%v arrows, want 20+", n)
	}
}
