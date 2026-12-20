// Package resources embeds bundled assets shipped inside the Locus binary.
package resources

import (
	"embed"
	"io/fs"
)

//go:embed skills/locus
var locusSkill embed.FS

// LocusSkillFS returns a read-only filesystem rooted at the bundled
// skills/locus directory.
func LocusSkillFS() (fs.FS, error) {
	return fs.Sub(locusSkill, "skills/locus")
}
