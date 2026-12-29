package danica

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
)

type danicaShield struct{ *shield.Tmpl }

func (c *char) newShield() {
	c.guardShield = &danicaShield{&shield.Tmpl{
		ActorIndex: c.Index(),
		Target:     -1,
		Name:       "Royal Aegis",
		Src:        c.Core.F,
		ShieldType: shield.DanicaSkill,
		Ele:        attributes.Electro,
		HP:         c.TotalAtk()*skillShieldAtk[c.TalentLvlSkill()] + skillShieldFlat[c.TalentLvlSkill()],
		Expires:    c.Core.F + anchorDur,
	}}
	c.Core.Player.Shields.Add(c.guardShield)
}

func (c *char) removeShield() {
	if c.guardShield != nil && c.guardShield.Expires > c.Core.F {
		c.guardShield.Expires = c.Core.F + 1
	}
	c.guardShield = nil
}
