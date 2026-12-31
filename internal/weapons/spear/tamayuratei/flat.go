package tamayuratei

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TamayurateiNoOhanashi, newFlat, "e06a19fe19ddeb2e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	m := flat.StatMod{Key: s.Key("tamayuratei"), Dur: 10 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.15 + float64(c.Refine)*0.05}
	common.FlatOnUse(s, c, action.ActionSkill, func() { c.AddStatMod(m) })
	return nil
}
