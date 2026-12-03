// Package main is the trusted command, a developer's tool run from the app's folder before a release. It reads
// a ranking of the web's most visited sites — a CSV of rank and site, as the Tranco list is published — and
// prints the first of them as the built-in list of trusted sites, sorted, one a line:
//
//	go run ./cmd/trusted ranking.csv 1000 > data/trusted/sites.txt
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

const (
	defaultCount = 1000 // sites taken from the ranking where no count is given
	header       = `# data/trusted/sites.txt — the built-in list of trusted sites: one site a line, in lower case, sorted.
# Written by: cmd/trusted (go run ./cmd/trusted), from a ranking of the web's most visited sites, for a release.
# Read by: pkg/services/link_security.go, at the start; a link whose site, or a site above it, stands here is marked trusted.
`
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "trusted:", err)
		os.Exit(1)
	}
}

// run reads the ranking the first argument names and prints the list of its first sites, as many as the second
// argument says.
func run(args []string, out io.Writer) (err error) {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: trusted ranking.csv [count]")
	}
	count := defaultCount
	if len(args) == 2 {
		if count, err = strconv.Atoi(args[1]); err != nil || count < 1 {
			return fmt.Errorf("the count %q is no number of sites", args[1])
		}
	}
	ranking, err := os.Open(args[0]) // #nosec G304 G703 -- the developer's own file, named on the command line
	if err != nil {
		return fmt.Errorf("opening the ranking: %w", err)
	}
	defer func() { err = errors.Join(err, ranking.Close()) }()
	sites, err := read(ranking, count)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, header+strings.Join(sites, "\n")+"\n")
	return err
}

// read returns the first count sites of a ranking, sorted and each once. A line's site is its last field; a
// line that names no site — a heading, a bare word — is passed over.
func read(ranking io.Reader, count int) ([]string, error) {
	var sites []string
	lines := bufio.NewScanner(ranking)
	for lines.Scan() && len(sites) < count {
		fields := strings.Split(strings.TrimSpace(lines.Text()), ",")
		site := strings.ToLower(strings.TrimSpace(fields[len(fields)-1]))
		address, err := domain.NormalizeAddress(site)
		if err != nil || domain.SiteOf(address) != strings.TrimPrefix(site, "www.") {
			continue
		}
		if site = domain.SiteOf(address); !slices.Contains(sites, site) {
			sites = append(sites, site)
		}
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("reading the ranking: %w", err)
	}
	if len(sites) == 0 {
		return nil, errors.New("the ranking names no site")
	}
	slices.Sort(sites)
	return sites, nil
}
