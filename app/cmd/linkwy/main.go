// Package main is the linkwy command: the program that serves Linkwy and runs its own commands.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/wojtek534/linkwy/app/cmd/internal/server"
	"github.com/wojtek534/linkwy/app/config"
	"github.com/wojtek534/linkwy/app/pkg/handlers"
)

// version is the build's version: a release build sets it through the linker, any other build keeps "dev".
var version = "dev"

const (
	usage = "usage: linkwy [serve | health | version]"

	healthTimeout = 3 * time.Second // how long health waits for the running program's answer
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:]))
}

// run carries out the command the arguments name and returns the program's exit code: 0 when it went well,
// 1 when the program could not start, stopped on an error or does not answer, 2 when the arguments name no command.
func run(ctx context.Context, args []string) int {
	commands := map[string]func(context.Context) error{
		"serve":   serve,
		"health":  health,
		"version": printVersion,
	}
	name := "serve"
	if len(args) == 1 {
		name = args[0]
	}
	command, known := commands[name]
	if len(args) > 1 || !known {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	if err := command(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "linkwy:", err)
		return 1
	}
	return 0
}

// printVersion prints the build's version.
func printVersion(context.Context) error {
	fmt.Println("linkwy", version)
	return nil
}

// serve answers requests until the program is told to stop or the server fails, then closes what it opened.
func serve(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	s, err := server.Start(ctx, version)
	if err != nil {
		return err
	}
	select {
	case err = <-s.Failed():
	case <-ctx.Done():
	}
	return errors.Join(err, s.Stop(ctx))
}

// health asks the Linkwy running on this computer whether it answers, on the port the settings name; it is
// what a container's health check runs, in an image that holds no other program to ask with.
func health(ctx context.Context) error {
	c, err := config.Load()
	if err != nil {
		return err
	}
	address := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(c.Port())) + handlers.PathUp
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return fmt.Errorf("asking %s: %w", address, err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("asking %s: %w", address, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("asking %s: it answered %d", address, response.StatusCode)
	}
	return nil
}
