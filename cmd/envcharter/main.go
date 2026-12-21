package main

import (
	"os"
	"runtime/debug"

	"github.com/codeonym-oss/envcharter/internal/cli"
)

// version is set by the release build. `go install` records it in the binary.
var version string

func main() {
	if info, ok := debug.ReadBuildInfo(); version == "" && ok {
		version = info.Main.Version
	}
	os.Exit(cli.Main(os.Args[1:], version, os.Stdin, os.Stdout, os.Stderr))
}
