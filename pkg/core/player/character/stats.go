package character

import (
	"slices"
	"strconv"
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

func (c *CharWrapper) Stats() ([attributes.EndStatType]float64, []any) {
	var sb strings.Builder
	var debugDetails []any

	// grab char stats

	var stats [attributes.EndStatType]float64
	copy(stats[:], c.BaseStats[:attributes.EndStatType])

	if c.debug {
		debugDetails = make([]any, 0, 2*len(c.mods.Mods))
	}

	expired := false
	for _, v := range c.mods.Mods {
		m, ok := v.(*StatMod)
		if !ok {
			continue
		}
		if m.Expiry() <= *c.f && m.Expiry() != -1 {
			expired = true
			continue
		}

		amt := m.Amount()
		reject := amt == nil
		addStats(&stats, amt)

		if !c.debug {
			continue
		}
		modStatus := make([]string, 0, 2)
		sb.WriteString(m.Key())
		if !reject {
			modStatus = append(
				modStatus,
				"status: added",
				"expiry_frame: "+strconv.Itoa(m.Expiry()),
			)
			modStatus = append(
				modStatus,
				attributes.PrettyPrintStatsSlice(amt)...,
			)
		} else {
			modStatus = append(
				modStatus,
				"status: rejected",
				"reason: conditions not met",
			)
		}
		debugDetails = append(debugDetails, sb.String(), modStatus)
		sb.Reset()
	}
	if expired {
		dropExpired[*StatMod](c)
	}

	return stats, debugDetails
}

func (c *CharWrapper) Stat(s attributes.Stat) float64 {
	val := c.BaseStats[s]
	for _, v := range c.mods.Mods {
		m, ok := v.(*StatMod)
		if !ok {
			continue
		}
		// ignore this mod if stat type doesnt match
		if m.AffectedStat != attributes.NoStat && m.AffectedStat != s {
			continue
		}
		// check expiry
		if m.Expiry() > *c.f || m.Expiry() == -1 {
			if amt := m.Amount(); amt != nil {
				val += amt[s]
			}
		}
	}

	return val
}

func (c *CharWrapper) NonExtraStat(s attributes.Stat) float64 {
	val := c.BaseStats[s]
	for _, v := range c.mods.Mods {
		m, ok := v.(*StatMod)
		if !ok {
			continue
		}
		// ignore this mod if stat type doesnt match
		if m.AffectedStat != attributes.NoStat && m.AffectedStat != s {
			continue
		}
		// is extra stat
		if m.Extra {
			continue
		}
		// check expiry
		if m.Expiry() > *c.f || m.Expiry() == -1 {
			if amt := m.Amount(); amt != nil {
				val += amt[s]
			}
		}
	}

	return val
}

func (c *CharWrapper) SelectStat(nonExtra bool, stat ...attributes.Stat) attributes.Stats {
	var stats attributes.Stats
	for _, k := range stat {
		stats[k] += c.BaseStats[k]
	}

	for _, v := range c.mods.Mods {
		m, ok := v.(*StatMod)
		if !ok {
			continue
		}
		// ignore this mod if stat type doesnt match
		if m.AffectedStat != attributes.NoStat && !slices.Contains(stat, m.AffectedStat) {
			continue
		}
		// skip if extra stat
		if nonExtra && m.Extra {
			continue
		}
		// check expiry
		if m.Expiry() > *c.f || m.Expiry() == -1 {
			if amt := m.Amount(); amt != nil {
				for _, k := range stat {
					stats[k] += amt[k]
				}
			}
		}
	}

	return stats
}

// addStats adds amt, which is nil or has every stat, to stats.
func addStats(stats *[attributes.EndStatType]float64, amt []float64) {
	if len(amt) != len(stats) {
		for k, v := range amt {
			stats[k] += v
		}
		return
	}
	a := (*[attributes.EndStatType]float64)(amt) // no bounds checks
	for k := range stats {
		stats[k] += a[k]
	}
}

// selectTotal is SelectStat for a base stat, its percentage and its flat bonus, put together as
// base * (1 + percent) + flat. MaxHP, TotalAtk and TotalDef are asked for many times per hit.
func (c *CharWrapper) selectTotal(nonExtra bool, base, percent, flat attributes.Stat) float64 {
	b, p, f := c.BaseStats[base], c.BaseStats[percent], c.BaseStats[flat]
	for _, v := range c.mods.Mods {
		m, ok := v.(*StatMod)
		if !ok {
			continue
		}
		if s := m.AffectedStat; s != attributes.NoStat && s != base && s != percent && s != flat {
			continue
		}
		if nonExtra && m.Extra {
			continue
		}
		if e := m.Expiry(); e > *c.f || e == -1 {
			if amt := m.Amount(); amt != nil {
				b += amt[base]
				p += amt[percent]
				f += amt[flat]
			}
		}
	}
	return b*(1+p) + f
}

func (c *CharWrapper) MaxHP() float64 {
	return c.selectTotal(false, attributes.BaseHP, attributes.HPP, attributes.HP)
}

func (c *CharWrapper) TotalAtk() float64 {
	return c.selectTotal(false, attributes.BaseATK, attributes.ATKP, attributes.ATK)
}

func (c *CharWrapper) TotalDef(nonExtra bool) float64 {
	return c.selectTotal(nonExtra, attributes.BaseDEF, attributes.DEFP, attributes.DEF)
}
