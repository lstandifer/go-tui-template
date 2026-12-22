// Package buildinfo exposes the binary's identity: its name, and a summary of
// the build it came from.
//
// The version itself is not stored here. It is the git tag the binary was
// built from, stamped into package main at link time:
//
//	go build -ldflags "-X main.version=$(git describe --tags --always --dirty)" .
//
// main passes it down to Read. The commit and build time need no ldflags: Go
// embeds the VCS state into every binary built from a git checkout.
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
const AppName = "go-tui-template"

// Info describes one build of the binary.
type Info struct {
	Version string // the git tag, e.g. v1.2.3; "dev" for an unstamped build
	Commit  string // the VCS revision, or "none"
	Date    string // the commit time (RFC 3339), or "unknown"
}

// Read returns the build summary for version, the value stamped into
// main.version. An unstamped build ("dev" or empty) falls back to the module
// version Go records for `go install module@vX.Y.Z`, which is the tag.
func Read(version string) Info {
	info := Info{Version: version, Commit: "none", Date: "unknown"}
	if info.Version == "" {
		info.Version = "dev"
	}

	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return info
	}

	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			if s.Value != "" {
				info.Commit = s.Value
			}
		case "vcs.time":
			if s.Value != "" {
				info.Date = s.Value
			}
		}
	}

	if info.Version == "dev" && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		info.Version = bi.Main.Version
	}

	return info
}

// String returns a multi-line human-readable build summary.
func (i Info) String() string {
	commit := i.Commit
	if len(commit) > 12 {
		commit = commit[:12]
	}

	return fmt.Sprintf(
		"version:  %s\ncommit:   %s\nbuilt:    %s\ngo:       %s\nplatform: %s/%s",
		i.Version, commit, i.Date, runtime.Version(), runtime.GOOS, runtime.GOARCH,
	)
}
