package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/internal/template/crystallize"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

type testMoondrift struct {
	expiry int
	pos    info.Point
}

func (m *testMoondrift) OnDestruct() {}
func (m *testMoondrift) Key() int    { return -7 }
func (m *testMoondrift) Type() construct.GeoConstructType {
	return construct.GeoConstructLunarCrystallize
}
func (m *testMoondrift) Expiry() int           { return m.expiry }
func (m *testMoondrift) IsLimited() bool       { return true }
func (m *testMoondrift) Count() int            { return 1 }
func (m *testMoondrift) Direction() info.Point { return info.DefaultDirection() }
func (m *testMoondrift) Pos() info.Point       { return m.pos }

// The Geo DMG Bonus is 50% instead of 20% on field under a crystallize shield or with moondrifts within 16m,
// moondrifts are looked for at the skill, on entering the field and every 2s; the increase stays for 1s after.
func TestNighttimeWhispersMoondrifts(t *testing.T) {
	const stay = "navia skill; delay(700);"
	const twice = "navia skill; delay(10); navia skill; delay(700);"
	const leave = "navia skill; delay(60); bennett attack; delay(150); navia attack; delay(300);"
	for _, tc := range []struct {
		name      string
		script    string
		moondrift int // frames from the skill, 0 = none
		shield    int
		distance  float64
		want      map[int]float64 // frames from the first skill, from the return to the field for the ones above 10000
	}{
		{name: "nothing", script: stay, want: map[int]float64{10: 0.2, 590: 0.2, 610: 0}},
		{name: "shield", script: stay, shield: 200, want: map[int]float64{10: 0.5, 190: 0.5, 250: 0.5, 270: 0.2}},
		{name: "first skill", script: stay, moondrift: 900, want: map[int]float64{10: 0.5, 300: 0.5, 590: 0.5, 610: 0}},
		{name: "moondrift is gone", script: stay, moondrift: 200, want: map[int]float64{10: 0.5, 290: 0.5, 310: 0.2}},
		{name: "return to the field", script: leave, moondrift: 900, want: map[int]float64{10: 0.5, 200: 0.2, 10010: 0.5, 10200: 0.5}},
		{name: "shield outlives moondrift", script: twice, moondrift: 150, shield: 500, want: map[int]float64{10: 0.5, 300: 0.5, 490: 0.5, 570: 0.2}},
		{name: "moondrift outlives shield", script: twice, moondrift: 900, shield: 90, want: map[int]float64{10: 0.5, 155: 0.5, 165: 0.5, 175: 0.5}},
		{name: "15m", script: twice, moondrift: 900, distance: 15, want: map[int]float64{130: 0.5}},
		{name: "17m", script: twice, moondrift: 900, distance: 17, want: map[int]float64{130: 0.2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			skill, back := -1, -1
			seen := map[int]bool{}
			play(t, []member{
				{name: "navia", weapon: "wastergreatsword", set: "nighttimewhispersintheechoingwoods", count: 4},
				{name: "bennett", weapon: "dullblade"},
			}, tc.script, opts{
				setup: func(c *core.Core) {
					c.Events.Subscribe(event.OnSkill, func(...any) {
						if skill < 0 {
							skill = c.F
						}
					}, "test-skill")
					c.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
						if args[1].(int) == 0 {
							back = c.F
						}
					}, "test-back")
					c.Events.Subscribe(event.OnInitialize, func(...any) {
						// the skill is the first action, so both are there before it
						if tc.moondrift > 0 {
							pos := c.Combat.Player().Pos().Add(info.Point{Y: max(tc.distance, 2)})
							c.Constructs.NewNoLimitCons(&testMoondrift{expiry: tc.moondrift, pos: pos}, false)
						}
						if tc.shield > 0 {
							c.Player.Shields.Add(crystallize.NewShield(0, attributes.Pyro, 0, 90, 0, tc.shield))
						}
					}, "test-start")
				},
				tick: func(c *core.Core) {
					if skill < 0 {
						return
					}
					for at, want := range tc.want {
						if c.F != skill+at && (back < 0 || c.F != back+at-10000) {
							continue
						}
						seen[at] = true
						if got := c.Player.ByIndex(0).Stat(attributes.GeoP); math.Abs(got-want) > 1e-9 {
							t.Errorf("frame %v: Geo DMG Bonus %v, want %v", at, got, want)
						}
					}
				},
			})
			if len(seen) != len(tc.want) {
				t.Errorf("checked %v of %v frames, skill at %v, back at %v", len(seen), len(tc.want), skill, back)
			}
		})
	}
}
