/*
Copyright © 2026 Leslie Standifer
built by go
*/
package main

import "github.com/lstandifer/go-tui-template/cmd"

// version is the git tag this binary was built from, stamped at link time:
//
//	go build -ldflags "-X main.version=$(git describe --tags --always --dirty)" .
//
// The Makefile does this; an unstamped build reports "dev".
var version = "dev"

func main() {
	cmd.Execute(version)
}
