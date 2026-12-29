package gear

import "testing"

// One blade per 0.3s: a hit on three enemies makes one blade, and 8 blades take 8 hits.
func TestSkywardPrideICD(t *testing.T) {
	team := []member{{name: "noelle", weapon: "skywardpride", stats: "er=2"}}
	r := play(t, team, "wait(400); noelle burst, attack:12;", opts{enemies: 3, spread: 0.5})
	var at []int
	for _, h := range r.named("Skyward Pride Proc") {
		// the enemies touch each other, so one blade damages several of them in the same frame
		if len(at) == 0 || at[len(at)-1] != h.SourceFrame {
			at = append(at, h.SourceFrame)
		}
	}
	if len(at) != 8 {
		t.Fatalf("blades at %v, want 8 different frames", at)
	}
	for i := 1; i < len(at); i++ {
		if at[i]-at[i-1] < 18 {
			t.Errorf("blades at %v, want 18 frames between them", at)
		}
	}
}
