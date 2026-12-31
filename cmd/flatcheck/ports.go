package main

import (
	"encoding/json"
	"strings"

	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/flat"
)

const portsFile = "ports.json"

// home is a directory with ports: what is registered there, by the names of a config, and the class of the weapon.
type home struct {
	Kind  string   `json:"kind"` // char, weapon, set
	Class string   `json:"class,omitempty"`
	Names []string `json:"names"`
}

// portsJSON is the list that teams.py draws from, so that no port is forgotten there.
func portsJSON() []byte {
	r := map[string]*home{}
	add := func(dir, kind, class, name string) {
		if r[dir] == nil {
			r[dir] = &home{Kind: kind, Class: class}
		}
		r[dir].Names = append(r[dir].Names, name)
	}
	chars, weapons, sets := flat.Ported()
	for _, p := range chars {
		class := info.ConvertWeaponClass(catalog.CharacterMap[p.Key].WeaponClass).String()
		if class == "polearm" {
			class = "spear" // as the directories are called
		}
		add(p.Home, "char", class, p.Key.String())
	}
	for _, p := range weapons {
		add(p.Home, "weapon", strings.Split(p.Home, "/")[1], p.Key.String())
	}
	for _, p := range sets {
		add(p.Home, "set", "", p.Key.String())
	}
	b, err := json.MarshalIndent(r, "", " ")
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

// unplayed are the ports that no team of the run had in a fight on both engines.
func (c *coverage) unplayed() (r []string) { //nolint:nonamedreturns // short
	chars, weapons, sets := flat.Ported()
	seen := map[string]bool{}
	for _, k := range []string{"char", "weapon", "set", "halfset"} {
		for x := range c.Seen[k] {
			seen[k[len(k)-3:]+x[strings.LastIndex(x, " ")+1:]] = true
		}
	}
	for _, p := range chars {
		if !seen["har"+p.Key.String()] {
			r = append(r, p.Home)
		}
	}
	for _, p := range weapons {
		if !seen["pon"+p.Key.String()] {
			r = append(r, p.Home)
		}
	}
	for _, p := range sets {
		if !seen["set"+p.Key.String()] {
			r = append(r, p.Home)
		}
	}
	return r
}
