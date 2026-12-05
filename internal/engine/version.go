package engine

import (
	"runtime"
	"runtime/debug"
	"strings"
)

// VersionLine is what `testudo version` prints: the package version the
// release build stamped (Version), else the revision and commit time the
// toolchain recorded, with "+dirty" for a build from a modified tree, and
// the Go version it was built with.
func VersionLine() string {
	info, _ := debug.ReadBuildInfo()
	return versionLine(Version, info)
}

func versionLine(stamped string, info *debug.BuildInfo) string {
	var b strings.Builder
	b.WriteString("testudo ")
	if stamped != "" {
		b.WriteString(stamped)
	} else {
		b.WriteString("development build")
	}
	var rev, at string
	var dirty bool
	goVersion := runtime.Version()
	if info != nil {
		if info.GoVersion != "" {
			goVersion = info.GoVersion
		}
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
			case "vcs.time":
				at = s.Value
			case "vcs.modified":
				dirty = s.Value == "true"
			}
		}
	}
	if rev != "" {
		if len(rev) > 12 {
			rev = rev[:12]
		}
		b.WriteString(" (" + rev)
		if dirty {
			b.WriteString("+dirty")
		}
		if at != "" {
			b.WriteString(", " + at)
		}
		b.WriteString(")")
	}
	b.WriteString(", " + goVersion)
	return b.String()
}
