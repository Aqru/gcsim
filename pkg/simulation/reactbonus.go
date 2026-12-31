package simulation

// A reaction DMG bonus set from the config, for Spiral Abyss disorders like
// "Lunar-Charged DMG dealt by characters increased by 50%".
//
//	flins char lvl=90/90 cons=0 talent=9,9,9 +params=[react_lunarcharged=50];
//
// The value is in percent and is added to the character's reaction bonus
// (ReactBonus), the same term artifact sets and passives use. Groups:
// superconduct, lunar, lunarcharged, lunarbloom, lunarcrystallize, stellar, stellarconduct, stellarswirl.

import (
	"strings"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const reactBonusParamPrefix = "react_"

var reactBonusGroups = map[string]func(attacks.AttackTag) bool{
	"superconduct": func(t attacks.AttackTag) bool { return t == attacks.AttackTagSuperconductDamage },
	"lunar":        func(t attacks.AttackTag) bool { return t.IsLunar() },
	"lunarcharged": func(t attacks.AttackTag) bool {
		return t == attacks.AttackTagReactionLunarCharge || t == attacks.AttackTagDirectLunarCharged
	},
	"lunarbloom": func(t attacks.AttackTag) bool { return t == attacks.AttackTagDirectLunarBloom },
	"lunarcrystallize": func(t attacks.AttackTag) bool {
		return t == attacks.AttackTagReactionLunarCrystallize || t == attacks.AttackTagDirectLunarCrystallize
	},
	"stellar":        func(t attacks.AttackTag) bool { return t.IsStellar() },
	"stellarconduct": func(t attacks.AttackTag) bool { return t == attacks.AttackTagDirectStellarConduct },
	"stellarswirl": func(t attacks.AttackTag) bool {
		return t == attacks.AttackTagReactionStellarSwirl || t == attacks.AttackTagDirectStellarSwirl
	},
}

// ReactBonusGroups lists the accepted `react_<group>` param names (for tests and docs).
func ReactBonusGroups() []string {
	out := make([]string, 0, len(reactBonusGroups))
	for k := range reactBonusGroups {
		out = append(out, k)
	}
	return out
}

func setupReactBonusParams(c *core.Core, profiles []info.CharacterProfile) {
	for i, p := range profiles {
		type bonus struct {
			match  func(attacks.AttackTag) bool
			amount float64
		}
		var bonuses []bonus
		for k, v := range p.Params {
			if !strings.HasPrefix(k, reactBonusParamPrefix) {
				continue
			}
			if m, ok := reactBonusGroups[strings.TrimPrefix(k, reactBonusParamPrefix)]; ok && v != 0 {
				bonuses = append(bonuses, bonus{m, float64(v) / 100})
			}
		}
		if len(bonuses) == 0 || i >= len(c.Player.Chars()) {
			continue
		}
		c.Player.Chars()[i].AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase("config-react-bonus", -1),
			Amount: func(ai info.AttackInfo) float64 {
				sum := 0.0
				for _, b := range bonuses {
					if b.match(ai.AttackTag) {
						sum += b.amount
					}
				}
				return sum
			},
		})
	}
}
