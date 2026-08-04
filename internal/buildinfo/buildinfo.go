// Package buildinfo exposes the binary's identity: its name and its version
// metadata.
//
// Version values are injected at link time via -ldflags (see the Makefile).
// When the binary is built without them — `go run`, `go install`, `go test` —
// the fallbacks are backfilled from the Go module's embedded VCS stamps.
package buildinfo

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

// AppName is the binary name. It also drives the command name shown in help,
// the directory searched under the user's config home, and the
// environment-variable prefix, so renaming the application is a change to this
// one constant. Keep it equal to the last element of the module path — the
// Makefile derives the binary name from there, and tools/rename assumes it.
const AppName = "go-template"

// Version, Commit, and Date are injected at link time, e.g.
// -ldflags "-X github.com/lesliestandifer/go-template/internal/buildinfo.Version=1.2.3".
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func init() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}

	// Go stamps the VCS state into the build info for binaries built from a
	// clean checkout, which covers `go install` where ldflags aren't set.
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			if Commit == "none" && s.Value != "" {
				Commit = s.Value
			}
		case "vcs.time":
			if Date == "unknown" && s.Value != "" {
				Date = s.Value
			}
		}
	}

	if Version == "dev" && info.Main.Version != "" && info.Main.Version != "(devel)" {
		Version = info.Main.Version
	}
}

// Short returns just the version string.
func Short() string { return Version }

// String returns a multi-line human-readable build summary.
func String() string {
	commit := Commit
	if len(commit) > 12 {
		commit = commit[:12]
	}

	return fmt.Sprintf(
		"version:  %s\ncommit:   %s\nbuilt:    %s\ngo:       %s\nplatform: %s/%s",
		Version, commit, Date, runtime.Version(), runtime.GOOS, runtime.GOARCH,
	)
}
