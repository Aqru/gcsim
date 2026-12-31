package flat

import (
	_ "embed"
	"path"
	"runtime"
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/keys"
)

// coreSource is the hash of the gcsim code that this package repeats, see cmd/flathash.
const coreSource = "56ddca44c19bf5f7"

type port struct {
	setup Setup
	stale bool // gcsim has changed since the port was made
	home  string
}

var (
	chars   = map[keys.Char]port{}
	weapons = map[keys.Weapon]port{}
	sets    = map[keys.Set]port{}
)

// The source of a port is the hash of the gcsim code it was made from; cmd/flathash writes it.
func RegisterChar(k keys.Char, f Setup, source string)     { chars[k] = made(f, source) }
func RegisterWeapon(k keys.Weapon, f Setup, source string) { weapons[k] = made(f, source) }
func RegisterSet(k keys.Set, f Setup, source string)       { sets[k] = made(f, source) }

func made(f Setup, source string) port {
	_, file, _, _ := runtime.Caller(2)
	_, home, _ := strings.Cut(path.Dir(file), "/internal/")
	return port{f, !live[source], home}
}

// names.txt has the strings of gcsim that can be names of statuses, and where they are; see cmd/flathash.
//
//go:embed names.txt
var names string

// foreign tells that gcsim has the status only in code that nobody on the team runs.
func (s *Sim) foreign(name string) bool {
	for line := range strings.Lines(names) {
		pattern, homes, _ := strings.Cut(strings.TrimSpace(line), " ")
		if ok, _ := path.Match(pattern, name); !ok {
			continue
		}
		for h := range strings.FieldsSeq(homes) {
			if h == "pkg" || s.homes[h] {
				return false
			}
		}
	}
	return true
}

func (s *Sim) setup(p port, kind string, k interface{ String() string }) Setup {
	f := p.get(kind, k)
	if p.home == "" {
		Refuse("%v %v: unknown place", kind, k)
	}
	s.homes[p.home] = true
	return f
}

func (p port) get(kind string, k interface{ String() string }) Setup {
	if p.setup == nil {
		Refuse("%v %v", kind, k)
	}
	if p.stale {
		Refuse("%v %v: gcsim has changed since the port", kind, k)
	}
	return p.setup
}

// NoEffect is a weapon without an effect.
func NoEffect(*Sim, *Char, int) func() { return nil }
