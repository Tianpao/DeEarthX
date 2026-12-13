package utils

// MixinClass represents the bytecode of a mixin class referenced by a mixin config.
type MixinClass struct {
	Name  string `json:"name"`
	Side  string `json:"side"` // common, client, or server config group
	Bytes []byte `json:"-"`
}

// MixinFile represents a mixin configuration file extracted from a jar.
type MixinFile struct {
	Name            string       `json:"name"`
	Data            string       `json:"data"`
	Refmap          []byte       `json:"-"` // optional refmap JSON (from the config's "refmap" field)
	Classes         []MixinClass `json:"-"`
	Environment     string       `json:"environment"` // registration environment, not the config filename
	Registered      bool         `json:"registered"`
	Incomplete      bool         `json:"incomplete"`
	DeclaredClasses int          `json:"declaredClasses"`
	UnreadClasses   []string     `json:"unreadClasses"`
	Warnings        []string     `json:"warnings"`
}

// InfoFile represents a mod metadata file extracted from a jar.
type InfoFile struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

// FileInfo is the core data unit for a mod jar file.
type FileInfo struct {
	Filename string      `json:"filename"`
	Hash     string      `json:"hash"`    // SHA1 hash
	Murmur2  uint32      `json:"murmur2"` // MurmurHash2 (CurseForge fingerprint)
	Mixins   []MixinFile `json:"mixins"`
	Infos    []InfoFile  `json:"infos"`
}

// SideVerdict is a source's classification of a mod's side compatibility.
// VerdictUnknown means the source has no data on the mod at all.
type SideVerdict int

const (
	VerdictUnknown SideVerdict = iota // source has no data on this mod
	VerdictClient                     // source says client-only
	VerdictServer                     // source says dual / server-capable
)
