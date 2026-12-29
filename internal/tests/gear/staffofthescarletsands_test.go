package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

func statMod(key string, dur int, s attributes.Stat, v float64) character.StatMod {
	m := make([]float64, attributes.EndStatType)
	m[s] = v
	return character.StatMod{Base: modifier.NewBase(key, dur), AffectedStat: s, Amount: func() []float64 { return m }}
}

// The stack buff reads EM. An EM buff must count once also on the frame when another buff runs out.
func TestScarletSandsCountsEMOnceWhenABuffEnds(t *testing.T) {
	stacked := false
	play(t, []member{{name: "raiden", weapon: "staffofthescarletsands", refine: 5, stats: "em=100 er=1"}}, "raiden skill, attack:20;", opts{
		seconds: 8,
		tick: func(c *core.Core) {
			ch := c.Player.Chars()[0]
			if c.F == 1 {
				ch.AddStatMod(statMod("test-short", 299, attributes.CR, 0.1))
				ch.AddStatMod(statMod("test-em", -1, attributes.EM, 150))
			}
			stacked = stacked || (c.F == 300 && ch.StatModIsActive("scarletsands-skill"))
			want := ch.Stat(attributes.ATK)
			stats, _ := ch.Stats()
			if got := stats[attributes.ATK]; math.Abs(got-want) > 1e-6 {
				t.Errorf("frame %v: flat ATK %v, want %v", c.F, got, want)
			}
		},
	})
	if !stacked {
		t.Error("no stack when the short buff ends")
	}
}

// The same for every kind of mod whose Amount reads stats or adds a status while the list is walked.
func TestModAmountSeesWholeListWhenAModEnds(t *testing.T) {
	r := play(t, []member{{name: "raiden", weapon: "beginnersprotector", stats: "em=100"}}, "raiden attack;", opts{})
	ch := r.c.Player.Chars()[0]
	atk := &info.AttackEvent{}
	m := make([]float64, attributes.EndStatType)
	for name, k := range map[string]struct {
		add func(key string, dur int, amount func() float64)
		get func() float64
	}{
		"attack": {func(key string, dur int, f func() float64) {
			ch.AddAttackMod(character.AttackMod{Base: modifier.NewBase(key, dur), Amount: func(*info.AttackEvent, info.Target) []float64 {
				m[attributes.DmgP] = f()
				return m
			}})
		}, func() float64 {
			atk.Snapshot.Stats[attributes.DmgP] = 0
			ch.ApplyAttackMods(atk, nil)
			return atk.Snapshot.Stats[attributes.DmgP]
		}},
		"cooldown": {func(key string, dur int, f func() float64) {
			ch.AddCooldownMod(character.CooldownMod{Base: modifier.NewBase(key, dur), Amount: func(action.Action) float64 { return f() }})
		}, func() float64 { return float64(ch.CDReduction(action.ActionSkill, 1) - 1) }},
		"damage reduction": {func(key string, dur int, f func() float64) {
			ch.AddDamageReductionMod(character.DamageReductionMod{Base: modifier.NewBase(key, dur), Amount: f})
		}, func() float64 { return ch.DamageReduction(0) }},
		"heal bonus": {func(key string, dur int, f func() float64) {
			ch.AddHealBonusMod(character.HealBonusMod{Base: modifier.NewBase(key, dur), Amount: f})
		}, func() float64 { return ch.HealBonus() }},
		"react bonus": {func(key string, dur int, f func() float64) {
			ch.AddReactBonusMod(character.ReactBonusMod{Base: modifier.NewBase(key, dur), Amount: func(info.AttackInfo) float64 { return f() }})
		}, func() float64 { return ch.ReactBonus(info.AttackInfo{}) }},
	} {
		zero := func() float64 { return 0 }
		k.add("base", -1, zero)
		before := k.get()
		k.add("ended", 0, zero)
		ch.AddStatMod(statMod("em", -1, attributes.EM, 150))
		k.add("reader", -1, func() float64 {
			ch.AddStatus("added-inside", 60, false)
			return ch.Stat(attributes.EM)
		})
		want := before + ch.Stat(attributes.EM)
		if got := k.get(); math.Abs(got-want) > 1e-6 {
			t.Errorf("%v: got %v, want %v", name, got, want)
		}
		if !ch.StatusIsActive("added-inside") {
			t.Errorf("%v: the status added inside Amount is lost", name)
		}
		if ch.StatusExpiry("ended") != 0 {
			t.Errorf("%v: the ended mod is still in the list", name)
		}
		for _, key := range []string{"base", "em", "reader", "added-inside"} {
			ch.DeleteStatus(key)
		}
	}
}

// Amount of an attack mod that takes all stats while a stat mod has just ended must not hide the next attack mods.
func TestModAmountMayTakeAllStats(t *testing.T) {
	r := play(t, []member{{name: "raiden", weapon: "beginnersprotector"}}, "raiden attack;", opts{})
	ch := r.c.Player.Chars()[0]
	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = 1
	ch.AddStatMod(statMod("ended", 0, attributes.EM, 150))
	for _, key := range []string{"a", "b", "c"} {
		ch.AddAttackMod(character.AttackMod{Base: modifier.NewBase(key, -1), Amount: func(*info.AttackEvent, info.Target) []float64 {
			ch.Stats()
			return m
		}})
	}
	atk := &info.AttackEvent{}
	ch.ApplyAttackMods(atk, nil)
	if got := atk.Snapshot.Stats[attributes.DmgP]; got != 3 {
		t.Errorf("DMG bonus %v, want 3", got)
	}
}
