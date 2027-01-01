package prospectorsdrill

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ProspectorsDrill, newFlat, "46bcb2eb2be5c920") }

var newFlat = common.FlatStruggle("prospectors-drill")
