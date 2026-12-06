// Package main exports one legacy Linkwy account to a portable library archive.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

func main() { os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr)) }

func run(ctx context.Context, args []string, out, diagnostics io.Writer) int {
	flags := flag.NewFlagSet("legacy-export", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	email := flags.String("user", "", "account email")
	dest := flags.String("out", "", "new archive file")
	if len(args) == 0 || strings.HasPrefix(args[0], "-") || args[0] == "" || flags.Parse(args[1:]) != nil || flags.NArg() != 0 || *email == "" || *dest == "" {
		fmt.Fprintln(diagnostics, "usage: legacy-export {postgres url} --user {email} --out {file}")
		return 2
	}
	if _, err := os.Lstat(*dest); !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(diagnostics, "output already exists or is inaccessible")
		return 1
	}
	rows, err := snapshot(ctx, args[0], *email)
	if err != nil {
		fmt.Fprintln(diagnostics, err)
		return 1
	}
	a, report, err := Convert(rows, time.Now())
	if err != nil {
		fmt.Fprintln(diagnostics, err)
		return 1
	}
	if err := publish(*dest, a); err != nil {
		fmt.Fprintln(diagnostics, err)
		return 1
	}
	report.print(out)
	return 0
}

func publish(path string, a *domain.Archive) error {
	part := path + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("could not create partial archive")
	}
	defer os.Remove(part)
	err = domain.WriteArchive(f, a)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errors.New("could not finish partial archive")
	}
	// A hard link publishes the complete inode atomically while refusing any competing destination.
	if err = os.Link(part, path); err != nil {
		return errors.New("could not publish archive to a new file")
	}
	return nil
}

func (r *Report) print(out io.Writer) {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "Kind\tWritten\tLeft behind\tReason")
	for _, kind := range slices.Sorted(maps.Keys(r.Written)) {
		var reasons []string
		skipped := 0
		for _, reason := range slices.Sorted(maps.Keys(r.Skipped[kind])) {
			count := r.Skipped[kind][reason]
			skipped += count
			reasons = append(reasons, fmt.Sprintf("%d %s", count, reason))
		}
		fmt.Fprintf(w, "%s\t%d\t%d\t%s\n", kind, r.Written[kind], skipped, strings.Join(reasons, ", "))
	}
	_ = w.Flush() // the archive is already published
}
