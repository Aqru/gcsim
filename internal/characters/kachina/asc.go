package kachina

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const a1Key = "kachina-a1"

// After a Nightsoul Burst Kachina's own Geo DMG Bonus increases
func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.GeoP] = 0.2
	c.Core.Events.Subscribe(event.OnNightsoulBurst, func(args ...any) {
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(a1Key, 12*60),
			AffectedStat: attributes.GeoP,
			Amount:       func() []float64 { return m },
		})
	}, a1Key)
}
