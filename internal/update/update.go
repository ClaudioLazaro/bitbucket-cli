// Package update implements self-update against GitHub releases: version
// comparison, release lookup, checksum verification, and archive extraction.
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
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

const (
	// DefaultRepo is the GitHub repository that publishes bk releases.
	DefaultRepo = "ClaudioLazaro/bitbucket-cli"
	// ChecksumsAsset is the release asset holding SHA256 sums.
	ChecksumsAsset = "checksums.txt"
	// ChecksumsSignatureAsset and ChecksumsCertificateAsset are the cosign
	// keyless signature material attached to releases.
	ChecksumsSignatureAsset   = "checksums.txt.sig"
	ChecksumsCertificateAsset = "checksums.txt.pem"
	maxDownload               = 512 << 20
)

// Asset is one release asset.
type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

// Release is the subset of the GitHub release API used by bk.
type Release struct {
	TagName string  `json:"tag_name"`
	Assets  []Asset `json:"assets"`
}

// Options configures a release check.
type Options struct {
	Repo           string
	APIURL         string
	CurrentVersion string
}

// LatestURL returns the GitHub API URL for the latest release.
func LatestURL(repo string) string {
	if repo == "" {
		repo = DefaultRepo
	}
	return fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
}

// Check fetches the latest release metadata.
func Check(ctx context.Context, client *http.Client, opts Options) (Release, string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	apiURL := strings.TrimSpace(opts.APIURL)
	if apiURL == "" {
		apiURL = LatestURL(opts.Repo)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return Release{}, "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "bk-upgrade")
	resp, err := client.Do(req)
	if err != nil {
		return Release{}, "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return Release{}, "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Release{}, "", fmt.Errorf("release API returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var release Release
	if err := json.Unmarshal(body, &release); err != nil {
		return Release{}, "", fmt.Errorf("decode release metadata: %w", err)
	}
	if strings.TrimSpace(release.TagName) == "" {
		return Release{}, "", fmt.Errorf("release metadata has no tag_name")
	}
	return release, NormalizeVersion(release.TagName), nil
}

// NormalizeVersion strips a leading v from a version tag.
func NormalizeVersion(version string) string {
	return strings.TrimPrefix(strings.TrimSpace(version), "v")
}

// CompareVersions compares two versions and returns -1, 0, or 1.
func CompareVersions(a, b string) int {
	partsA := parseVersion(a)
	partsB := parseVersion(b)
	for i := 0; i < 3; i++ {
		if partsA[i] < partsB[i] {
			return -1
		}
		if partsA[i] > partsB[i] {
			return 1
		}
	}
	preA, preB := preRelease(a), preRelease(b)
	switch {
	case preA == preB:
		return 0
	case preA == "":
		return 1
	case preB == "":
		return -1
	case preA < preB:
		return -1
	default:
		return 1
	}
}

func parseVersion(version string) [3]int {
	var out [3]int
	normalized := NormalizeVersion(version)
	if i := strings.IndexAny(normalized, "-+"); i >= 0 {
		normalized = normalized[:i]
	}
	parts := strings.Split(normalized, ".")
	for i := 0; i < len(parts) && i < 3; i++ {
		n, _ := strconv.Atoi(strings.TrimSpace(parts[i]))
		out[i] = n
	}
	return out
}

func preRelease(version string) string {
	normalized := NormalizeVersion(version)
	if i := strings.Index(normalized, "-"); i >= 0 {
		rest := normalized[i+1:]
		if j := strings.Index(rest, "+"); j >= 0 {
			rest = rest[:j]
		}
		return rest
	}
	return ""
}

// IsNewer reports whether latest is newer than current. A "dev" current
// version is treated as older than any release.
func IsNewer(latest, current string) bool {
	c := NormalizeVersion(current)
	if c == "" || c == "dev" || strings.HasPrefix(c, "0.0.0-") {
		return true
	}
	return CompareVersions(latest, c) > 0
}

// AssetName returns the release archive name for a platform.
func AssetName(goos, goarch string) string {
	if goos == "windows" {
		return fmt.Sprintf("bk_%s_%s.zip", goos, goarch)
	}
	return fmt.Sprintf("bk_%s_%s.tar.gz", goos, goarch)
}

// ApplyOptions configures a release installation.
type ApplyOptions struct {
	TargetPath      string
	GOOS            string
	GOARCH          string
	Repo            string
	VerifySignature bool
	CosignPath      string
	LogOut          io.Writer
}

// DownloadAndApply downloads the archive for the given platform, verifies its
// SHA256 against checksums.txt, extracts the bk binary, and atomically replaces
// targetPath.
func DownloadAndApply(ctx context.Context, client *http.Client, release Release, targetPath, goos, goarch string, logOut io.Writer) error {
	return Apply(ctx, client, release, ApplyOptions{
		TargetPath: targetPath,
		GOOS:       goos,
		GOARCH:     goarch,
		LogOut:     logOut,
	})
}

// Apply downloads and installs a release, optionally verifying the cosign
// keyless signature of checksums.txt before trusting its checksums.
func Apply(ctx context.Context, client *http.Client, release Release, opts ApplyOptions) error {
	if client == nil {
		client = http.DefaultClient
	}
	goos, goarch := opts.GOOS, opts.GOARCH
	if goos == "" {
		goos = runtime.GOOS
	}
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	assetName := AssetName(goos, goarch)
	archiveAsset := findAsset(release.Assets, assetName)
	if archiveAsset == nil {
		return fmt.Errorf("release %s has no asset %s", release.TagName, assetName)
	}
	checksumsAsset := findAsset(release.Assets, ChecksumsAsset)
	if checksumsAsset == nil {
		return fmt.Errorf("release %s has no %s asset; refusing to install without checksum verification", release.TagName, ChecksumsAsset)
	}
	checksumsData, err := download(ctx, client, checksumsAsset.URL)
	if err != nil {
		return fmt.Errorf("download checksums: %w", err)
	}
	if opts.VerifySignature {
		if err := VerifyChecksumsSignature(ctx, client, release, checksumsData, opts.Repo, opts.CosignPath, opts.LogOut); err != nil {
			return err
		}
	}
	expected, err := checksumFor(string(checksumsData), assetName)
	if err != nil {
		return err
	}
	if opts.LogOut != nil {
		fmt.Fprintf(opts.LogOut, "Downloading %s from %s\n", assetName, release.TagName)
	}
	archiveData, err := download(ctx, client, archiveAsset.URL)
	if err != nil {
		return fmt.Errorf("download archive: %w", err)
	}
	actual := sha256.Sum256(archiveData)
	if !strings.EqualFold(hex.EncodeToString(actual[:]), expected) {
		return fmt.Errorf("checksum mismatch for %s: got %s, want %s", assetName, hex.EncodeToString(actual[:]), expected)
	}
	binary, err := extractBinary(archiveData, assetName)
	if err != nil {
		return err
	}
	return replaceExecutable(opts.TargetPath, binary)
}

// VerifyChecksumsSignature verifies the keyless cosign signature of
// checksums.txt using the sig/pem assets in the release. cosign must be
// available on PATH or via BK_COSIGN/cosignPath.
func VerifyChecksumsSignature(ctx context.Context, client *http.Client, release Release, checksumsData []byte, repo, cosignPath string, logOut io.Writer) error {
	if client == nil {
		client = http.DefaultClient
	}
	sigAsset := findAsset(release.Assets, ChecksumsSignatureAsset)
	certAsset := findAsset(release.Assets, ChecksumsCertificateAsset)
	if sigAsset == nil || certAsset == nil {
		return fmt.Errorf("release %s is missing %s or %s; cannot verify signature", release.TagName, ChecksumsSignatureAsset, ChecksumsCertificateAsset)
	}
	sigData, err := download(ctx, client, sigAsset.URL)
	if err != nil {
		return fmt.Errorf("download signature: %w", err)
	}
	certData, err := download(ctx, client, certAsset.URL)
	if err != nil {
		return fmt.Errorf("download certificate: %w", err)
	}
	cosign := cosignPath
	if cosign == "" {
		cosign = os.Getenv("BK_COSIGN")
	}
	if cosign == "" {
		found, lookErr := exec.LookPath("cosign")
		if lookErr != nil {
			return fmt.Errorf("cosign is required to verify the release signature: install cosign or pass --verify-signature only when it is available")
		}
		cosign = found
	}
	if repo == "" {
		repo = DefaultRepo
	}
	dir, err := os.MkdirTemp("", "bk-verify-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	checksumsPath := filepath.Join(dir, ChecksumsAsset)
	sigPath := filepath.Join(dir, ChecksumsSignatureAsset)
	certPath := filepath.Join(dir, ChecksumsCertificateAsset)
	if err := os.WriteFile(checksumsPath, checksumsData, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(sigPath, sigData, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(certPath, certData, 0o600); err != nil {
		return err
	}
	identity := "^https://github\\.com/" + regexp.QuoteMeta(repo) + "/.*$"
	if logOut != nil {
		fmt.Fprintf(logOut, "Verifying release signature with cosign\n")
	}
	cmd := exec.CommandContext(ctx, cosign,
		"verify-blob",
		"--certificate", certPath,
		"--signature", sigPath,
		"--certificate-identity-regexp", identity,
		"--certificate-oidc-issuer", "https://token.actions.githubusercontent.com",
		checksumsPath,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("cosign signature verification failed: %v: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func findAsset(assets []Asset, name string) *Asset {
	for i := range assets {
		if assets[i].Name == name {
			return &assets[i]
		}
	}
	return nil
}

func download(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "bk-upgrade")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxDownload {
		return nil, fmt.Errorf("download exceeds %d bytes", maxDownload)
	}
	return data, nil
}

func checksumFor(checksums, filename string) (string, error) {
	for _, line := range strings.Split(strings.ReplaceAll(checksums, "\r\n", "\n"), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[len(fields)-1], "*")
		if name == filename {
			sum := strings.ToLower(fields[0])
			if len(sum) != 64 {
				return "", fmt.Errorf("invalid SHA256 for %s in %s", filename, ChecksumsAsset)
			}
			if _, err := hex.DecodeString(sum); err != nil {
				return "", fmt.Errorf("invalid SHA256 for %s: %w", filename, err)
			}
			return sum, nil
		}
	}
	return "", fmt.Errorf("%s has no checksum entry for %s", ChecksumsAsset, filename)
}

func extractBinary(archive []byte, assetName string) ([]byte, error) {
	if strings.HasSuffix(assetName, ".zip") {
		return extractZip(archive)
	}
	return extractTarGz(archive)
}

func extractTarGz(archive []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("open gzip archive: %w", err)
	}
	defer gz.Close()
	tarReader := tar.NewReader(gz)
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read tar archive: %w", err)
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		base := filepath.Base(header.Name)
		if base == "bk" || base == "bk.exe" {
			data, err := io.ReadAll(io.LimitReader(tarReader, maxDownload))
			if err != nil {
				return nil, err
			}
			return data, nil
		}
	}
	return nil, fmt.Errorf("archive does not contain a bk binary")
}

func extractZip(archive []byte) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("open zip archive: %w", err)
	}
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		base := filepath.Base(file.Name)
		if base == "bk" || base == "bk.exe" {
			rc, err := file.Open()
			if err != nil {
				return nil, err
			}
			data, readErr := io.ReadAll(io.LimitReader(rc, maxDownload))
			rc.Close()
			if readErr != nil {
				return nil, readErr
			}
			return data, nil
		}
	}
	return nil, fmt.Errorf("archive does not contain a bk binary")
}

func replaceExecutable(targetPath string, binary []byte) error {
	dir := filepath.Dir(targetPath)
	mode := os.FileMode(0o755)
	if info, err := os.Stat(targetPath); err == nil {
		if info.Mode()&0o111 != 0 {
			mode = info.Mode().Perm()
		}
	}
	tmp, err := os.CreateTemp(dir, ".bk-upgrade-*")
	if err != nil {
		return fmt.Errorf("create temporary binary: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(binary); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, targetPath); err != nil {
		return fmt.Errorf("replace %s: %w", targetPath, err)
	}
	return nil
}
