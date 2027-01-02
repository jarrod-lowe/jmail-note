// Package note has what core is told about notes. They need no more code than that, as core saves them itself.
package note

import (
	_ "embed"

	"github.com/jarrod-lowe/jmail-core/contract"
)

// Type is what core calls them.
const Type = "note"

// manifest is explained in core's TYPE-CONTRACT.md.
//
//go:embed manifest.json
var manifest []byte

// Manifest gives what core is told, or an error if it breaks the contract.
func Manifest() (contract.Manifest, error) { return contract.ParseManifest(manifest) }
