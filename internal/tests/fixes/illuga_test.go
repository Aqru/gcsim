package fixes

import "testing"

// Illuga's Burst gives 21 stacks of Nightingale's Song and 5 more for every Geo Construct that stands or appears
// during it, 15 at most. Each stack adds flat DMG to one Geo hit of the active character.
func TestIllugaSongsFromConstructs(t *testing.T) {
	const spend = " ningguang attack:45;"
	for _, x := range []struct {
		name, script string
		want         int
	}{
		{"no construct", "illuga burst;" + spend, 21},
		{"built before the Burst", "ningguang skill; illuga burst;" + spend, 26},
		{"built during the Burst", "illuga burst; ningguang skill;" + spend, 26},
		{"built before and during it", "albedo skill; illuga burst; ningguang skill;" + spend, 31},
		{"four of them", "zhongli skill; albedo skill; ningguang skill; illuga burst; albedo skill;" + spend, 36},
	} {
		r := play(t, []member{
			{name: "illuga", weapon: "beginnersprotector", em: 100},
			{name: "ningguang", weapon: "apprenticesnotes"},
			{name: "albedo", weapon: "dullblade"},
			{name: "zhongli", weapon: "beginnersprotector"},
		}, 1, 0.3, "illuga attack; wait(90); "+x.script, nil)
		got := 1 // the hit of the Burst uses up one itself
		for i := range r.hits {
			if (r.hits[i].Info.ActorIndex == 1 || r.hits[i].Info.ActorIndex == 2) && r.hits[i].Info.FlatDmg > 0 {
				got++
			}
		}
		if got != x.want {
			t.Errorf("%v: %v hits got a song, want %v", x.name, got, x.want)
		}
	}
}
