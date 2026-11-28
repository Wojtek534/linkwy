// Package main is the linkwy command: the program that serves Linkwy and runs its own commands.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/wojtek534/linkwy/app/pkg/services"
)

// version is the build's version: a release build sets it through the linker, any other build keeps "dev".
var version = "dev"

const usage = "usage: linkwy [version]"

func main() {
	os.Exit(run(context.Background(), os.Args[1:]))
}

// run carries out the command the arguments name and returns the program's exit code: 0 when it went well,
// 1 when the program could not start, 2 when the arguments name no command.
func run(ctx context.Context, args []string) int {
	switch {
	case len(args) == 1 && args[0] == "version":
		fmt.Println("linkwy", version)
		return 0
	case len(args) > 0:
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	c, err := services.NewContainer(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "linkwy:", err)
		return 1
	}
	fmt.Printf("linkwy %s, the %s edition: the data is in %s, its schema at %s\n",
		version, c.Config.Edition, c.Database.Path, c.Database.SchemaVersion)
	fmt.Println("linkwy: nothing is served yet, so the program stops here")
	if err := c.Shutdown(); err != nil {
		fmt.Fprintln(os.Stderr, "linkwy:", err)
		return 1
	}
	return 0
}
