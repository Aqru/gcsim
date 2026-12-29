package simulation

// genshin-lab patch (vendor-patches/gcsim/0003-abyss-effects.patch):
// Spiral Abyss buff cards that `add stats` cannot express. Values are percent, per character:
//
//	flins char lvl=90/90 cons=0 talent=9,9,9 +params=[abyss_dmg_skill=20];
//
// abyss_dmg_normal covers Normal and Charged Attacks ("Normal and Charged Attack DMG +20%"),
// abyss_dmg_skill, abyss_dmg_burst: DMG bonus of that attack type,
// abyss_cdr: Elemental Skill and Burst cooldowns shortened by this much.

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

var abyssDmgParams = map[string][]attacks.AttackTag{
	"abyss_dmg_normal": {attacks.AttackTagNormal, attacks.AttackTagExtra},
	"abyss_dmg_skill":  {attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold},
	"abyss_dmg_burst":  {attacks.AttackTagElementalBurst},
}

func setupAbyssCards(c *core.Core, profiles []info.CharacterProfile) {
	for i, p := range profiles {
		if i >= len(c.Player.Chars()) {
			break
		}
		char := c.Player.Chars()[i]
		buffs := map[attacks.AttackTag][]float64{}
		for name, tags := range abyssDmgParams {
			v := p.Params[name]
			if v == 0 {
				continue
			}
			m := make([]float64, attributes.EndStatType)
			m[attributes.DmgP] = float64(v) / 100
			for _, t := range tags {
				buffs[t] = m
			}
		}
		if len(buffs) > 0 {
			char.AddAttackMod(character.AttackMod{
				Base: modifier.NewBase("abyss-card-dmg", -1),
				Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
					return buffs[atk.Info.AttackTag]
				},
			})
		}
		if v := p.Params["abyss_cdr"]; v != 0 {
			char.AddCooldownMod(character.CooldownMod{
				Base: modifier.NewBase("abyss-card-cdr", -1),
				Amount: func(a action.Action) float64 {
					if a == action.ActionSkill || a == action.ActionBurst {
						return -float64(v) / 100
					}
					return 0
				},
			})
		}
	}
}
