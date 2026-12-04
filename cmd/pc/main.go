package main

import (
	"os"

	"github.com/gucheen/project-commands/internal/app"
)

var version = "dev"

func main() {
	os.Exit(app.Run(os.Args[1:], app.DefaultIO(version)))
}
