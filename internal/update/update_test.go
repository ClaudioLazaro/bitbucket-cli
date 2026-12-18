package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func tarGzWithFile(t *testing.T, name, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(content))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func zipWithFile(t *testing.T, name, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.2.3", "1.2.3", 0},
		{"v1.2.4", "1.2.3", 1},
		{"1.2.3", "1.2.4", -1},
		{"1.10.0", "1.9.9", 1},
		{"1.0.0", "1.0.0-rc1", 1},
		{"1.0.0-rc1", "1.0.0", -1},
		{"1.0.0-rc2", "1.0.0-rc1", 1},
	}
	for _, test := range cases {
		if got := CompareVersions(test.a, test.b); got != test.want {
			t.Fatalf("CompareVersions(%q, %q) = %d, want %d", test.a, test.b, got, test.want)
		}
	}
	if !IsNewer("0.2.0", "dev") || !IsNewer("0.2.0", "0.1.0") {
		t.Fatal("expected newer versions")
	}
	if IsNewer("0.1.0", "0.1.0") || IsNewer("0.0.9", "0.1.0") {
		t.Fatal("unexpected newer version")
	}
}

func newReleaseServer(t *testing.T, archive []byte, assets map[string][]byte) (*httptest.Server, string) {
	t.Helper()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/latest":
			var list []Asset
			names := map[string]bool{}
			for name := range assets {
				names[name] = true
			}
			names["bk_linux_amd64.tar.gz"] = true
			for name := range names {
				list = append(list, Asset{Name: name, URL: server.URL + "/" + name})
			}
			_ = json.NewEncoder(w).Encode(Release{TagName: "v0.2.0", Assets: list})
		default:
			if data, ok := assets[r.URL.Path[1:]]; ok {
				_, _ = w.Write(data)
				return
			}
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return server, server.URL + "/releases/latest"
}

func TestCheckAndApplyTarGz(t *testing.T) {
	archive := tarGzWithFile(t, "bk", "new-binary")
	checksums := []byte(sha256Hex(archive) + "  bk_linux_amd64.tar.gz\n")
	server, apiURL := newReleaseServer(t, archive, map[string][]byte{
		"bk_linux_amd64.tar.gz": archive,
		"checksums.txt":         checksums,
	})
	_ = server
	ctx := context.Background()
	release, latest, err := Check(ctx, server.Client(), Options{APIURL: apiURL, CurrentVersion: "0.1.0"})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if latest != "0.2.0" || release.TagName != "v0.2.0" || !IsNewer(latest, "0.1.0") {
		t.Fatalf("release = %+v latest = %q", release, latest)
	}
	target := filepath.Join(t.TempDir(), "bk")
	if err := os.WriteFile(target, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	if err := DownloadAndApply(ctx, server.Client(), release, target, "linux", "amd64", &log); err != nil {
		t.Fatalf("DownloadAndApply: %v", err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "new-binary" {
		t.Fatalf("target content = %q", data)
	}
	info, _ := os.Stat(target)
	if info.Mode()&0o111 == 0 {
		t.Fatalf("target is not executable: %v", info.Mode())
	}
	if !strings.Contains(log.String(), "Downloading") {
		t.Fatalf("log = %q", log.String())
	}
}

func TestApplyRejectsChecksumMismatch(t *testing.T) {
	archive := tarGzWithFile(t, "bk", "malicious")
	checksums := []byte(strings.Repeat("0", 64) + "  bk_linux_amd64.tar.gz\n")
	server, apiURL := newReleaseServer(t, archive, map[string][]byte{
		"bk_linux_amd64.tar.gz": archive,
		"checksums.txt":         checksums,
	})
	release, _, err := Check(context.Background(), server.Client(), Options{APIURL: apiURL})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	target := filepath.Join(t.TempDir(), "bk")
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	err = DownloadAndApply(context.Background(), server.Client(), release, target, "linux", "amd64", nil)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("err = %v, want checksum mismatch", err)
	}
	data, _ := os.ReadFile(target)
	if string(data) != "old" {
		t.Fatalf("target modified despite checksum mismatch: %q", data)
	}
}

func TestApplyRejectsMissingChecksumAsset(t *testing.T) {
	archive := tarGzWithFile(t, "bk", "new")
	server, apiURL := newReleaseServer(t, archive, map[string][]byte{
		"bk_linux_amd64.tar.gz": archive,
	})
	release, _, err := Check(context.Background(), server.Client(), Options{APIURL: apiURL})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	target := filepath.Join(t.TempDir(), "bk")
	err = DownloadAndApply(context.Background(), server.Client(), release, target, "linux", "amd64", nil)
	if err == nil || !strings.Contains(err.Error(), "checksums.txt") {
		t.Fatalf("err = %v, want refusal without checksums", err)
	}
}

func TestApplyWindowsZip(t *testing.T) {
	archive := zipWithFile(t, "bk.exe", "windows-binary")
	checksums := []byte(sha256Hex(archive) + "  bk_windows_amd64.zip\n")
	server, apiURL := newReleaseServer(t, archive, map[string][]byte{
		"bk_windows_amd64.zip": archive,
		"checksums.txt":        checksums,
	})
	release, _, err := Check(context.Background(), server.Client(), Options{APIURL: apiURL})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	target := filepath.Join(t.TempDir(), "bk.exe")
	if err := DownloadAndApply(context.Background(), server.Client(), release, target, "windows", "amd64", nil); err != nil {
		t.Fatalf("DownloadAndApply zip: %v", err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "windows-binary" {
		t.Fatalf("target = %q err=%v", data, err)
	}
}

func TestChecksumForErrors(t *testing.T) {
	if _, err := checksumFor("garbage", "file"); err == nil {
		t.Fatal("expected missing checksum error")
	}
	if _, err := checksumFor("xyz  file", "file"); err == nil {
		t.Fatal("expected invalid checksum error")
	}
	if got, err := checksumFor(strings.Repeat("A", 64)+" *file", "file"); err != nil || got != strings.Repeat("a", 64) {
		t.Fatalf("got = %q err = %v", got, err)
	}
}

func makeCosignScript(t *testing.T, exitCode string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args.txt")
	script := filepath.Join(dir, "cosign")
	body := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$BK_COSIGN_ARGS_FILE\"\nexit " + exitCode + "\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BK_COSIGN_ARGS_FILE", argsFile)
	return script, argsFile
}

func TestApplyVerifiesCosignSignature(t *testing.T) {
	archive := tarGzWithFile(t, "bk", "signed-binary")
	checksums := []byte(sha256Hex(archive) + "  bk_linux_amd64.tar.gz\n")
	server, apiURL := newReleaseServer(t, archive, map[string][]byte{
		"bk_linux_amd64.tar.gz": archive,
		"checksums.txt":         checksums,
		"checksums.txt.sig":     []byte("c2ln"),
		"checksums.txt.pem":     []byte("cert"),
	})
	release, _, err := Check(context.Background(), server.Client(), Options{APIURL: apiURL})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	script, argsFile := makeCosignScript(t, "0")
	target := filepath.Join(t.TempDir(), "bk")
	if err := Apply(context.Background(), server.Client(), release, ApplyOptions{
		TargetPath:      target,
		GOOS:            "linux",
		GOARCH:          "amd64",
		Repo:            DefaultRepo,
		VerifySignature: true,
		CosignPath:      script,
	}); err != nil {
		t.Fatalf("Apply with signature: %v", err)
	}
	args, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("read cosign args: %v", err)
	}
	text := string(args)
	for _, want := range []string{"verify-blob", "--certificate", "--signature", "--certificate-identity-regexp", "https://token.actions.githubusercontent.com", "checksums.txt"} {
		if !strings.Contains(text, want) {
			t.Fatalf("cosign args missing %q:\n%s", want, text)
		}
	}
	if !strings.Contains(text, regexp.QuoteMeta(DefaultRepo)) {
		t.Fatalf("cosign args missing repo identity: %s", text)
	}
	data, _ := os.ReadFile(target)
	if string(data) != "signed-binary" {
		t.Fatalf("target = %q", data)
	}
}

func TestApplyRejectsBadCosignSignature(t *testing.T) {
	archive := tarGzWithFile(t, "bk", "evil")
	checksums := []byte(sha256Hex(archive) + "  bk_linux_amd64.tar.gz\n")
	server, apiURL := newReleaseServer(t, archive, map[string][]byte{
		"bk_linux_amd64.tar.gz": archive,
		"checksums.txt":         checksums,
		"checksums.txt.sig":     []byte("bad"),
		"checksums.txt.pem":     []byte("bad"),
	})
	release, _, err := Check(context.Background(), server.Client(), Options{APIURL: apiURL})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	script, _ := makeCosignScript(t, "1")
	target := filepath.Join(t.TempDir(), "bk")
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	err = Apply(context.Background(), server.Client(), release, ApplyOptions{
		TargetPath:      target,
		GOOS:            "linux",
		GOARCH:          "amd64",
		VerifySignature: true,
		CosignPath:      script,
	})
	if err == nil || !strings.Contains(err.Error(), "cosign signature verification failed") {
		t.Fatalf("err = %v, want cosign failure", err)
	}
	data, _ := os.ReadFile(target)
	if string(data) != "old" {
		t.Fatalf("target modified after failed verification: %q", data)
	}
}

func TestApplyRequiresSignatureAssetsAndCosign(t *testing.T) {
	archive := tarGzWithFile(t, "bk", "new")
	checksums := []byte(sha256Hex(archive) + "  bk_linux_amd64.tar.gz\n")
	server, apiURL := newReleaseServer(t, archive, map[string][]byte{
		"bk_linux_amd64.tar.gz": archive,
		"checksums.txt":         checksums,
	})
	release, _, err := Check(context.Background(), server.Client(), Options{APIURL: apiURL})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	target := filepath.Join(t.TempDir(), "bk")
	err = Apply(context.Background(), server.Client(), release, ApplyOptions{
		TargetPath:      target,
		GOOS:            "linux",
		GOARCH:          "amd64",
		VerifySignature: true,
		CosignPath:      "/nonexistent/cosign",
	})
	if err == nil || !strings.Contains(err.Error(), "checksums.txt.sig") {
		t.Fatalf("err = %v, want missing signature error", err)
	}

	server2, apiURL2 := newReleaseServer(t, archive, map[string][]byte{
		"bk_linux_amd64.tar.gz": archive,
		"checksums.txt":         checksums,
		"checksums.txt.sig":     []byte("sig"),
		"checksums.txt.pem":     []byte("pem"),
	})
	release2, _, err := Check(context.Background(), server2.Client(), Options{APIURL: apiURL2})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	t.Setenv("BK_COSIGN", "")
	t.Setenv("PATH", t.TempDir())
	err = Apply(context.Background(), server2.Client(), release2, ApplyOptions{
		TargetPath:      target,
		GOOS:            "linux",
		GOARCH:          "amd64",
		VerifySignature: true,
	})
	if err == nil || !strings.Contains(err.Error(), "cosign is required") {
		t.Fatalf("err = %v, want missing cosign error", err)
	}
}
