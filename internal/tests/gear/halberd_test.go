package gear

import "testing"

// Every enemy hit by the swing takes the extra damage, then nobody for 10s.
func TestHalberdHitsAllEnemies(t *testing.T) {
	team := []member{{name: "xiangling", weapon: "halberd"}}
	r := play(t, team, "xiangling attack:40;", opts{enemies: 2, spread: 0.5, seconds: 15})
	hits := r.named("Halberd Proc")
	if len(hits) != 4 {
		t.Fatalf("procs: %v, want 4", len(hits))
	}
	if d := hits[1].SourceFrame - hits[0].SourceFrame; d > 3 {
		t.Errorf("%v frames between the procs, want at most 3", d)
	}
	if d := hits[2].SourceFrame - hits[0].SourceFrame; d < 600 {
		t.Errorf("second round %v frames after the first, want 600 or more", d)
	}
}
