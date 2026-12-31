package prospectorsdrill

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ProspectorsDrill, newFlat, "b5027951a1e95be8") }

var newFlat = common.FlatStruggle("prospectors-drill")
