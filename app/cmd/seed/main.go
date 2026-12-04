// Package main adds the fixed speed-test library to the development desktop's local user. It never fetches
// its reserved addresses and is safe to repeat: an existing seed is left in place.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/wojtek534/linkwy/app/pkg/seed"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	c, err := services.NewContainer(ctx, "dev")
	if err != nil {
		return err
	}
	var result error
	if c.LocalUser == nil {
		result = errors.New("seed requires the desktop edition's local user")
	} else {
		result = seed.Populate(ctx, c.ORM, c.LocalUser.ID)
	}
	if result == nil {
		fmt.Printf("seed: %d links and %d notes are ready in %s\n", seed.Links, seed.Notes, c.DataDir)
	}
	return errors.Join(result, c.Shutdown(ctx))
}
