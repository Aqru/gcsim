package simulation

// The Origins of the Imaginarium Theater's Brilliant Blessings, the first step of each reaction. The player owns them for the
// whole fight, so the params go on any one character:
//
//	furina char lvl=90/90 cons=0 talent=9,9,9 +params=[theater_vaporize=25,theater_vaporize_sec=6];
//
// theater_vaporize: Vaporize takes this many percent of Pyro and Hydro RES off the opponent.
// theater_crystal_<element> (pyro, hydro, electro, cryo): picking up a shard of that Crystallize gives the whole party this many
// percent of DMG bonus of the element and of Geo. The blessing collects the shards every theater_crystal_<element>_pick seconds.
// theater_crystal_hydro works on Lunar-Crystallize too, and theater_crystal_hydro_lunar is its DMG bonus.
// <name>_sec: how long the effect stays.
//
// Superconduct, Stormgale and Frostsquall with their later steps are in theater_stacks.go. Of these two only the Origins: numbers of
// the later steps are in the game data, but not what their extra hits deal.

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const theaterSecond = 60

var theaterCrystals = []struct {
	name string
	stat attributes.Stat
	on   []event.Event
}{
	{"theater_crystal_pyro", attributes.PyroP, []event.Event{event.OnCrystallizePyro}},
	{"theater_crystal_hydro", attributes.HydroP, []event.Event{event.OnCrystallizeHydro}},
	{"theater_crystal_electro", attributes.ElectroP, []event.Event{event.OnCrystallizeElectro}},
	{"theater_crystal_cryo", attributes.CryoP, []event.Event{event.OnCrystallizeCryo}},
}

func setupTheaterBlessings(c *core.Core, profiles []info.CharacterProfile) {
	for _, p := range profiles {
		if p.Params["theater_vaporize"] > 0 {
			addTheaterVaporize(c, p.Params["theater_vaporize"], p.Params["theater_vaporize_sec"])
		}
		for _, x := range theaterCrystals {
			if p.Params[x.name] > 0 {
				addTheaterCrystal(c, p.Params, x.name, x.stat, x.on)
			}
		}
	}
	if p := firstTheater(profiles, theaterSuperconduct); p != nil {
		addTheaterSuperconduct(c, p)
	}
	addTheaterWind(c, firstTheater(profiles, theaterStormgale), firstTheater(profiles, theaterFrostsquall))
}

// firstTheater gives the params of the first character with this one: a blessing is one for the whole team.
func firstTheater(profiles []info.CharacterProfile, name string) map[string]int {
	for _, p := range profiles {
		if p.Params[name] > 0 {
			return p.Params
		}
	}
	return nil
}

func addTheaterVaporize(c *core.Core, percent, seconds int) {
	c.Events.Subscribe(event.OnVaporize, func(args ...any) {
		t, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		for _, e := range []attributes.Element{attributes.Pyro, attributes.Hydro} {
			t.AddResistMod(info.ResistMod{
				Base:  modifier.NewBaseWithHitlag("theater-vaporize-"+e.String(), seconds*theaterSecond),
				Ele:   e,
				Value: -float64(percent) / 100,
			})
		}
	}, "theater-vaporize")
}

func addTheaterCrystal(c *core.Core, params map[string]int, name string, stat attributes.Stat, on []event.Event) {
	m := make([]float64, attributes.EndStatType)
	m[stat] = float64(params[name]) / 100
	m[attributes.GeoP] = m[stat]
	lunar := float64(params[name+"_lunar"]) / 100
	frames := params[name+"_sec"] * theaterSecond
	mercy := func() {
		for _, char := range c.Player.Chars() {
			char.AddStatMod(character.StatMod{
				Base:         modifier.NewBaseWithHitlag(name, frames),
				AffectedStat: attributes.NoStat,
				Amount:       func() []float64 { return m },
			})
			if lunar > 0 {
				char.AddReactBonusMod(character.ReactBonusMod{
					Base: modifier.NewBaseWithHitlag(name+"-lunar", frames),
					Amount: func(ai info.AttackInfo) float64 {
						if reactBonusGroups["lunarcrystallize"](ai.AttackTag) {
							return lunar
						}
						return 0
					},
				})
			}
		}
	}
	// The shards lie until the blessing collects them, all at once.
	pick := params[name+"_pick"] * theaterSecond
	waits := false
	for _, ev := range on {
		c.Events.Subscribe(ev, func(...any) {
			if waits {
				return
			}
			waits = true
			next := pick - c.F%max(pick, 1)
			c.Tasks.Add(func() { waits = false; mercy() }, next)
		}, name)
	}
	if lunar > 0 {
		c.Events.Subscribe(event.OnLunarCrystallize, func(...any) { mercy() }, name+"-lunar")
	}
}
