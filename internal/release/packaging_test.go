package release

import (
	"encoding/json"
	"strings"
	"testing"
)

func sampleChecksums() Checksums {
	return Checksums{
		"bk_darwin_amd64.tar.gz": strings.Repeat("a", 64),
		"bk_darwin_arm64.tar.gz": strings.Repeat("b", 64),
		"bk_linux_amd64.tar.gz":  strings.Repeat("c", 64),
		"bk_linux_arm64.tar.gz":  strings.Repeat("d", 64),
		"bk_windows_amd64.zip":   strings.Repeat("e", 64),
	}
}

func TestParseChecksums(t *testing.T) {
	sums, err := ParseChecksums([]byte(strings.Repeat("A", 64) + "  bk_linux_amd64.tar.gz\n" + strings.Repeat("b", 64) + " *bk_windows_amd64.zip\r\n"))
	if err != nil {
		t.Fatalf("ParseChecksums: %v", err)
	}
	if sums["bk_linux_amd64.tar.gz"] != strings.Repeat("a", 64) || sums["bk_windows_amd64.zip"] != strings.Repeat("b", 64) {
		t.Fatalf("sums = %+v", sums)
	}
	if _, err := ParseChecksums([]byte("not-a-hash  file\n")); err == nil {
		t.Fatal("expected invalid hash error")
	}
	if _, err := ParseChecksums([]byte("\n")); err == nil {
		t.Fatal("expected empty checksums error")
	}
}

func TestHomebrewFormula(t *testing.T) {
	formula, err := HomebrewFormula("v1.2.3", "acme/bk", sampleChecksums())
	if err != nil {
		t.Fatalf("HomebrewFormula: %v", err)
	}
	for _, want := range []string{
		"class Bk < Formula",
		`version "1.2.3"`,
		`homepage "https://github.com/acme/bk"`,
		"https://github.com/acme/bk/releases/download/v1.2.3/bk_darwin_arm64.tar.gz",
		strings.Repeat("c", 64),
		`bin.install "bk"`,
	} {
		if !strings.Contains(formula, want) {
			t.Fatalf("formula missing %q:\n%s", want, formula)
		}
	}
	broken := sampleChecksums()
	delete(broken, "bk_linux_arm64.tar.gz")
	if _, err := HomebrewFormula("1.2.3", "acme/bk", broken); err == nil || !strings.Contains(err.Error(), "bk_linux_arm64.tar.gz") {
		t.Fatalf("err = %v, want missing asset error", err)
	}
}

func TestScoopAndWingetManifests(t *testing.T) {
	scoopText, err := ScoopManifest("1.2.3", "acme/bk", sampleChecksums())
	if err != nil {
		t.Fatalf("ScoopManifest: %v", err)
	}
	var scoop map[string]any
	if err := json.Unmarshal([]byte(scoopText), &scoop); err != nil {
		t.Fatalf("invalid scoop JSON: %v\n%s", err, scoopText)
	}
	arch := scoop["architecture"].(map[string]any)["64bit"].(map[string]any)
	if arch["hash"] != strings.Repeat("e", 64) || !strings.Contains(arch["url"].(string), "v1.2.3/bk_windows_amd64.zip") {
		t.Fatalf("scoop arch = %+v", arch)
	}
	if scoop["bin"] != "bk.exe" {
		t.Fatalf("scoop bin = %v", scoop["bin"])
	}

	winget, err := WingetManifest("1.2.3", "acme/bk", sampleChecksums())
	if err != nil {
		t.Fatalf("WingetManifest: %v", err)
	}
	for _, want := range []string{
		"PackageIdentifier: acme.bk",
		`PackageVersion: "1.2.3"`,
		"InstallerUrl: \"https://github.com/acme/bk/releases/download/v1.2.3/bk_windows_amd64.zip\"",
		"InstallerSha256: " + strings.ToUpper(strings.Repeat("e", 64)),
		"PortableCommandAlias: bk",
	} {
		if !strings.Contains(winget, want) {
			t.Fatalf("winget missing %q:\n%s", want, winget)
		}
	}
}
