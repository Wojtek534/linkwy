// Package main is the linkwy command: the program that serves Linkwy and runs its own commands.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wojtek534/linkwy/app/pkg/handlers"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

// version is the build's version: a release build sets it through the linker, any other build keeps "dev".
var version = "dev"

const (
	usage = "usage: linkwy [serve | version]"

	// No request may hold a connection for ever: its headers, its whole body and its answer each have a time.
	readHeaderTimeout = 10 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 60 * time.Second
	idleTimeout       = 2 * time.Minute
	shutdownTimeout   = 10 * time.Second // how long a stop waits for the requests being answered
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:]))
}

// run carries out the command the arguments name and returns the program's exit code: 0 when it went well,
// 1 when the program could not start or stopped on an error, 2 when the arguments name no command.
func run(ctx context.Context, args []string) int {
	switch {
	case len(args) == 1 && args[0] == "version":
		fmt.Println("linkwy", version)
		return 0
	case len(args) == 0, len(args) == 1 && args[0] == "serve":
		if err := serve(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "linkwy:", err)
			return 1
		}
		return 0
	default:
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
}

// serve builds the container, starts the tasks and answers requests until the program is told to stop; it then
// lets the requests being answered end, and closes what it opened.
func serve(ctx context.Context) (err error) {
	c, err := services.NewContainer(ctx, version)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, c.Shutdown(ctx)) }()
	router, err := handlers.NewRouter(c)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              c.Config.Address(),
		Handler:           router,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	c.Tasks.Start(ctx)

	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }() // ends when the server is shut down below, or cannot listen
	logx.Info("linkwy is listening", "address", server.Addr)

	select {
	case err := <-failed:
		return fmt.Errorf("listening on %s: %w", server.Addr, err)
	case <-ctx.Done():
	}
	logx.Info("linkwy is stopping")
	stopping, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(stopping); err != nil {
		return fmt.Errorf("stopping the server: %w", err)
	}
	return nil
}
