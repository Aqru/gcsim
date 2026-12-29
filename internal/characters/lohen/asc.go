package lohen

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a4Key            = "lohen-a4"
	hexereiKey       = "lohen-hexerei"
	highSpiritsKey   = "lohen-high-spirits"
	highSpiritsCDKey = "lohen-high-spirits-cd"
)

var cryoReactions = []event.Event{
	event.OnSwirlCryo,
	event.OnCrystallizeCryo,
	event.OnSuperconduct,
	event.OnFrozen,
	event.OnMelt,
	event.OnStellarSwirl,
	event.OnStellarConduct,
}

// Cryo reactions of teammates while he is in the mode
func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.15
	buff := func(char *character.CharWrapper) {
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(a4Key, 8*60),
			AffectedStat: attributes.ATKP,
			Amount: func() []float64 {
				return m
			},
		})
	}

	hook := func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		if !c.StatusIsActive(skillKey) {
			return
		}
		index := args[1].(*info.AttackEvent).Info.ActorIndex
		if index == c.Index() {
			return
		}
		buff(c.Core.Player.ByIndex(index))
		buff(c.CharWrapper)
	}

	for _, evt := range cryoReactions {
		c.Core.Events.Subscribe(evt, hook, a4Key)
	}
}

func (c *char) TalentLvlSkill() int {
	if c.StatusIsActive(highSpiritsKey) {
		return c.Character.TalentLvlSkill() + 1
	}
	return c.Character.TalentLvlSkill()
}

func (c *char) gainHighSpirits() {
	if c.StatusIsActive(highSpiritsCDKey) {
		return
	}
	c.AddStatus(highSpiritsCDKey, 18*60, true)

	dur := 9 * 60
	for _, char := range c.Core.Player.Chars() {
		if char.Index() == c.Index() {
			continue
		}
		if max(char.TalentLvlAttack(), char.TalentLvlSkill(), char.TalentLvlBurst()) >= c.Character.TalentLvlSkill() {
			dur += 6 * 60
			break
		}
	}
	c.AddStatus(highSpiritsKey, dur, true)
}

// hexereiBuff is for a special skill or a burst that had at least half of the maximum Will to Win
func (c *char) hexereiBuff(will float64) {
	if !c.IsHexerei || c.Core.Player.GetHexereiCount() < 2 || will < c.maxWill()/2 {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = 0.4
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBaseWithHitlag(hexereiKey, 6*60),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			switch atk.Info.AttackTag {
			case attacks.AttackTagNormal, attacks.AttackTagExtra:
				return m
			default:
				return nil
			}
		},
	})
}
