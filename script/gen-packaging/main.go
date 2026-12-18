// Command gen-packaging writes Homebrew, Scoop, and Winget manifests for a
// release from its checksums.txt.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/release"
)

func main() {
	version := flag.String("version", "", "release version without leading v")
	repo := flag.String("repo", release.DefaultRepo, "GitHub repository owner/name")
	checksumsPath := flag.String("checksums", "dist/checksums.txt", "path to checksums.txt")
	outDir := flag.String("out", "dist/packaging", "output directory")
	flag.Parse()
	if *version == "" {
		fmt.Fprintln(os.Stderr, "missing --version")
		os.Exit(1)
	}
	data, err := os.ReadFile(*checksumsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read checksums: %v\n", err)
		os.Exit(1)
	}
	sums, err := release.ParseChecksums(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse checksums: %v\n", err)
		os.Exit(1)
	}
	formula, err := release.HomebrewFormula(*version, *repo, sums)
	if err != nil {
		fmt.Fprintf(os.Stderr, "homebrew formula: %v\n", err)
		os.Exit(1)
	}
	scoop, err := release.ScoopManifest(*version, *repo, sums)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scoop manifest: %v\n", err)
		os.Exit(1)
	}
	winget, err := release.WingetManifest(*version, *repo, sums)
	if err != nil {
		fmt.Fprintf(os.Stderr, "winget manifest: %v\n", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir: %v\n", err)
		os.Exit(1)
	}
	files := map[string]string{
		"bk.rb":   formula,
		"bk.json": scoop,
		"bk.yaml": winget,
	}
	for name, content := range files {
		path := filepath.Join(*outDir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", path, err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}
}
