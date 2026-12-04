// Package main is the styles command, a developer's tool on the app's stylesheet: it writes the reference of
// the theme API from styles/, and scans the templates for a colour written outside the tokens.
package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
)

const (
	usage = "usage: styles reference [--check] | styles scan"

	stylesDir     = "styles"
	entryFile     = "app.css"
	referenceFile = "styles/reference.md"
	templateFile  = "data/theme-template.css"
	iconsDir      = "data/icons/linkwy"
)

// scanned lists the folders in which a colour must come from a token: where markup and its classes are written.
func scanned() []string {
	return []string{"templates", "pkg/webcomponents"}
}

func main() {
	os.Exit(run(os.Args[1:]))
}

// run carries out the command and returns the exit code: 0 when it went well, 1 when the reference is stale,
// the scan found something or a file could not be read, 2 when the arguments name no command.
func run(args []string) int {
	var err error
	switch {
	case slices.Equal(args, []string{"reference"}):
		err = writeReference()
	case slices.Equal(args, []string{"reference", "--check"}):
		err = checkReference()
	case slices.Equal(args, []string{"scan"}):
		err = scanFolders()
	default:
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "styles:", err)
		return 1
	}
	return 0
}

// writeReference writes the reference as the stylesheet stands.
func writeReference() error {
	reference, err := buildReference(os.DirFS("."))
	if err != nil {
		return err
	}
	if err := os.WriteFile(referenceFile, reference, 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", referenceFile, err)
	}
	template, err := buildThemeTemplate(os.DirFS("."))
	if err != nil {
		return err
	}
	if err := os.WriteFile(templateFile, template, 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", templateFile, err)
	}
	fmt.Println("styles: wrote", referenceFile)
	return nil
}

// checkReference fails when the reference on disk is not what the stylesheet gives today.
func checkReference() error {
	reference, err := buildReference(os.DirFS("."))
	if err != nil {
		return err
	}
	current, err := os.ReadFile(referenceFile)
	if err != nil {
		return fmt.Errorf("reading %s: %w", referenceFile, err)
	}
	if !bytes.Equal(current, reference) {
		return fmt.Errorf("%s is stale: run `make theme-ref`", referenceFile)
	}
	template, err := buildThemeTemplate(os.DirFS("."))
	if err != nil {
		return err
	}
	kept, err := os.ReadFile(templateFile)
	if err != nil {
		return fmt.Errorf("reading %s: %w", templateFile, err)
	}
	if !bytes.Equal(kept, template) {
		return fmt.Errorf("%s is stale: run `make theme-ref`", templateFile)
	}
	fmt.Println("styles: the reference is up to date")
	return nil
}

// scanFolders prints every colour written outside the tokens and fails when there is one.
func scanFolders() error {
	findings, files, err := scanTree(os.DirFS("."), scanned())
	if err != nil {
		return err
	}
	for _, finding := range findings {
		fmt.Println(finding)
	}
	if len(findings) > 0 {
		return fmt.Errorf("colours written outside the tokens: %d", len(findings))
	}
	fmt.Printf("styles: %d files scanned, every colour is a token\n", files)
	return nil
}
