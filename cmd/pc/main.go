package main

import (
	"os"
	"runtime/debug"

	"github.com/gucheen/project-commands/internal/app"
)

var version = "dev"

func resolveVersion() string {
	if version != "" && version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func main() {
	os.Exit(app.Run(os.Args[1:], app.DefaultIO(resolveVersion())))
}
