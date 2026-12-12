// SPDX-License-Identifier: AGPL-3.0-only

// Package pinned fetches the programs the repository pins by release:
// TinyGo, the compiler that builds the physics package to WebAssembly;
// cosign and the Flux CLI, which sign and publish a release; Tailscale's
// client, with which a workflow joins the tailnet; kube-bench, which
// audits a k3s node; OpenTofu, which manages the accounts outside the
// machine; vmalert-tool, which tests the cluster's alert rules; and
// gltfpack, which packs the sailors' models. Each is downloaded into the repository's .dev folder,
// the way Go fetches the toolchain go.mod names, and checked against the
// SHA-256 pinned below before anything is unpacked or run.
package pinned

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// release pins one platform's file of a GitHub release. Renovate updates
// the tags and the digests together (renovate.json).
type release struct {
	repo     string // owner/name on GitHub
	platform string // GOOS-GOARCH
	tag      string
	sha256   string
}

var releases = []release{
	{"tinygo-org/tinygo", "darwin-amd64", "v0.45.0", "75b73c69374a6a71b2e21dedd5d244bb3a8c2fd680c3df2fa5c2576319501979"},
	{"tinygo-org/tinygo", "darwin-arm64", "v0.45.0", "3feb25a3f5c0a9f95351724bd587611ff80fba29a6e26100d777ff8fe5c513a7"},
	{"tinygo-org/tinygo", "linux-amd64", "v0.45.0", "a8557e525b8b125b02ca52b6ece5ec3bd9bda8e6d9a04321a3b3a9c5c82bc8a8"},
	{"tinygo-org/tinygo", "linux-arm64", "v0.45.0", "20884c786bd891a6dc7f195d9fd71ddf2a9554039a039d9d5b986667cfb81576"},

	{"sigstore/cosign", "darwin-amd64", "v3.1.6", "a91eebd5824c1d40a2f3fb730a65f470ec0acf99e5c63dc7b79c322eeb9b5549"},
	{"sigstore/cosign", "darwin-arm64", "v3.1.6", "0ce6045c42e9f21427b3a8b70d54b130ca35cdd88a38358cc303fc6fec7366ba"},
	{"sigstore/cosign", "linux-amd64", "v3.1.6", "318a99ade4156a0c4113aa983b46c0a0830fa7896a096c63121ee47b610a94c6"},
	{"sigstore/cosign", "linux-arm64", "v3.1.6", "bbb2ebc765f483cf9fac42da8763dddc2b55b350ee12ea0c44a520a6d6d52334"},

	{"fluxcd/flux2", "darwin-amd64", "v2.10.1", "0e083b1a53887ffee1624c67de74eea3ed9d7fd0215efb4b4090c8cc97abb824"},
	{"fluxcd/flux2", "darwin-arm64", "v2.10.1", "c0a8dc285c568905ae38e25074985f3181c82a3c8d66316959561f27a626909d"},
	{"fluxcd/flux2", "linux-amd64", "v2.10.1", "967365ff84aabc97871827ff33713ef0c09f62dd83c18759e3a5e39adcea9285"},
	{"fluxcd/flux2", "linux-arm64", "v2.10.1", "da18ddb25c9614405d9e2f13ad014fd660bfcbe7218674cabf9325db73f811e2"},

	{"aquasecurity/kube-bench", "linux-amd64", "v0.17.0", "6cdba6e4a191beca209270b4ff8d4f49405a865532b648f29c3b97ab110567ff"},
	{"aquasecurity/kube-bench", "linux-arm64", "v0.17.0", "e711180a24be81e69dc6f18ca3f8ebeac2614b78696ffe26887d923b66a232c0"},

	{"opentofu/opentofu", "darwin-arm64", "v1.13.11", "c8ee182ccaef2385133724d5267143aa209908f959abfa90be327348f21d9c4e"},
	{"opentofu/opentofu", "linux-amd64", "v1.13.11", "a1a6709a90d0e83a8ad8108df9a1aeec7e9d33127670e5a4ccbe244125a79e44"},
	{"opentofu/opentofu", "linux-arm64", "v1.13.11", "f161e2190a1b1c743748bc73acb2a0d9f139e01334d10fbf5213ced0cf7484aa"},

	{"VictoriaMetrics/VictoriaMetrics", "darwin-arm64", "v1.158.0", "e699be2f47038eb84fae86b44e00a74132e7cddbc85656c87cf5d4ac70865438"},
	{"VictoriaMetrics/VictoriaMetrics", "linux-amd64", "v1.158.0", "1da7a2f0011b1ef80dce5b5fd58e5b1d9f864088802785ba63b7d92f950b5334"},
	{"VictoriaMetrics/VictoriaMetrics", "linux-arm64", "v1.158.0", "f7f397cc13a1e7da64acf979ee78efd446d87ecc9a3988451317c3481c590b72"},

	{"zeux/meshoptimizer", "darwin-arm64", "v1.3", "1002fe6a437aa005eca541502c27b8d2b184f91f4ad0c6d282e3614a1e35e75a"},
}

// byHand pins what is not a GitHub release, which Renovate cannot follow:
// Tailscale's static client, from its own site. go run ./tools/machine
// -pin <version> moves it, with the digests Tailscale publishes beside
// each file. Any client from 1.94 on joins with a federated identity.
var byHand = []release{
	{tailscaleSite, "linux-amd64", "1.104.1", "108d1d96ecf410d305571e173516f27038f870919a9b89c914a167c6d33a4528"},
	{tailscaleSite, "linux-arm64", "1.104.1", "f60294374967f3dfd8cf57bbbd474d6cfce32d123e3a8ddeab82a87940daa806"},
}

// tailscaleSite is where Tailscale publishes its stable static clients.
const tailscaleSite = "pkgs.tailscale.com/stable"

// Tool is a program pinned by release.
type Tool struct {
	// Name is the program's, and its folder's under .dev.
	Name string
	repo string
	// asset names the release's file for a version and platform.
	asset func(version, goos, goarch string) string
	// bin is the program's path in the unpacked archive, for a version and
	// GOARCH; nil when the release's file is the program itself.
	bin func(version, goarch string) string
	// size says how much the first use downloads.
	size string
	// platforms are where the tool must be pinned: the machines that build
	// and release, and the Mac that develops, unless only workflows run it.
	platforms []string
}

// Platforms are where the tool is pinned.
func (t Tool) Platforms() []string {
	if t.platforms != nil {
		return t.platforms
	}
	return []string{"linux-amd64", "linux-arm64", "darwin-arm64"}
}

// fixed is a path in an archive that is the same for every version.
func fixed(p string) func(string, string) string { return func(string, string) string { return p } }

var (
	// TinyGo builds the physics package to WebAssembly.
	TinyGo = Tool{
		Name: "tinygo", repo: "tinygo-org/tinygo", bin: fixed("tinygo/bin/tinygo"), size: "about 180 MB",
		asset: func(v, goos, goarch string) string { return "tinygo" + v + "." + goos + "-" + goarch + ".tar.gz" },
	}
	// Cosign signs and verifies images and artifacts with Sigstore.
	Cosign = Tool{
		Name: "cosign", repo: "sigstore/cosign", size: "about 140 MB",
		asset: func(_, goos, goarch string) string { return "cosign-" + goos + "-" + goarch },
	}
	// Flux is Flux's command line, which pushes and tags OCI artifacts.
	Flux = Tool{
		Name: "flux", repo: "fluxcd/flux2", bin: fixed("flux"), size: "about 25 MB",
		asset: func(v, goos, goarch string) string { return "flux_" + v + "_" + goos + "_" + goarch + ".tar.gz" },
	}
	// Tailscale is Tailscale's client, tailscale; its daemon, tailscaled,
	// is beside it.
	Tailscale = Tool{
		Name: "tailscale", repo: tailscaleSite, size: "about 30 MB", platforms: []string{"linux-amd64", "linux-arm64"},
		bin:   func(v, goarch string) string { return "tailscale_" + v + "_" + goarch + "/tailscale" },
		asset: func(v, _, goarch string) string { return "tailscale_" + v + "_" + goarch + ".tgz" },
	}
	// KubeBench checks a node against the CIS Kubernetes Benchmark; its
	// profiles are in cfg, beside it.
	KubeBench = Tool{
		Name: "kube-bench", repo: "aquasecurity/kube-bench", bin: fixed("kube-bench"), size: "about 20 MB", platforms: []string{"linux-amd64", "linux-arm64"},
		asset: func(v, goos, goarch string) string { return "kube-bench_" + v + "_" + goos + "_" + goarch + ".tar.gz" },
	}
	// OpenTofu plans and applies what the accounts workflow manages: the
	// zone at Cloudflare, the tunnel, and the secrets they make.
	OpenTofu = Tool{
		Name: "tofu", repo: "opentofu/opentofu", bin: fixed("tofu"), size: "about 30 MB",
		asset: func(v, goos, goarch string) string { return "tofu_" + v + "_" + goos + "_" + goarch + ".tar.gz" },
	}
	// VMAlertTool runs the unit tests of the cluster's alert rules
	// (vmalert-tool unittest), from VictoriaMetrics' archive of its
	// utilities: the release the cluster's vmalert runs.
	VMAlertTool = Tool{
		Name: "vmalert-tool", repo: "VictoriaMetrics/VictoriaMetrics", bin: fixed("vmalert-tool-prod"), size: "about 140 MB",
		asset: func(v, goos, goarch string) string { return "vmutils-" + goos + "-" + goarch + "-v" + v + ".tar.gz" },
	}
	// Gltfpack is meshoptimizer's gltfpack built for the machine: the npm
	// package's WebAssembly build cannot compress textures. Only the Mac
	// builds the sailors' models, so only the Mac's is pinned.
	Gltfpack = Tool{
		Name: "gltfpack", repo: "zeux/meshoptimizer", bin: fixed("gltfpack"), size: "about 2 MB", platforms: []string{"darwin-arm64"},
		asset: func(_, goos, _ string) string {
			return "gltfpack-" + map[string]string{"darwin": "macos", "linux": "ubuntu"}[goos] + ".zip"
		},
	}
)

// base is where GitHub's releases are downloaded from, and site where
// the others are, by their repo; tests replace them.
var (
	base = "https://github.com"
	site = "https://"
)

// pins are every pin, GitHub's releases and the others.
func pins() []release { return slices.Concat(releases, byHand) }

// url is where a pinned file is downloaded from.
func (t Tool) url(r release, version string) string {
	asset := t.asset(version, runtime.GOOS, runtime.GOARCH)
	if r.repo == tailscaleSite {
		return site + r.repo + "/" + asset
	}
	return fmt.Sprintf("%s/%s/releases/download/%s/%s", base, r.repo, r.tag, asset)
}

// maxUnpacked bounds what an archive may unpack to; TinyGo is about 1.2 GB.
const maxUnpacked = 4 << 30

// Version is the release of the tool the repository pins, without its "v".
func (t Tool) Version() string {
	for _, r := range pins() {
		if r.repo == t.repo {
			return strings.TrimPrefix(r.tag, "v")
		}
	}
	return ""
}

// SHA256 is the digest of the tool's file pinned for a platform,
// GOOS-GOARCH, or "" if it is pinned for none.
func (t Tool) SHA256(platform string) string {
	r, _ := t.releaseFor(platform)
	return r.sha256
}

// releaseFor is the tool's pin for a platform, GOOS-GOARCH.
func (t Tool) releaseFor(platform string) (release, error) {
	for _, r := range pins() {
		if r.repo == t.repo && r.platform == platform {
			return r, nil
		}
	}
	return release{}, fmt.Errorf("%s: no pinned release for %s", t.Name, platform)
}

// Ensure returns the path of the pinned program under dir (the
// repository's .dev folder), downloading and unpacking it the first time.
func (t Tool) Ensure(ctx context.Context, dir string, log io.Writer) (string, error) {
	r, err := t.releaseFor(runtime.GOOS + "-" + runtime.GOARCH)
	if err != nil {
		return "", err
	}
	version := strings.TrimPrefix(r.tag, "v")
	root := filepath.Join(dir, t.Name, version)
	file := t.Name
	if t.bin != nil {
		file = t.bin(version, runtime.GOARCH)
	}
	bin := filepath.Join(root, filepath.FromSlash(file))
	done := filepath.Join(root, ".complete")
	if exists(done) && exists(bin) {
		return bin, nil
	}

	url := t.url(r, version)
	fmt.Fprintf(log, "%s: downloading %s %s for %s (%s, once)\n", t.Name, t.Name, version, r.platform, t.size)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	download, err := os.CreateTemp(dir, t.Name+"-download-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(download.Name())
	defer download.Close()
	if err := fetch(ctx, url, download, r.sha256); err != nil {
		return "", fmt.Errorf("%s: %w", t.Name, err)
	}

	// Unpack beside the final folder and rename, so an interrupted run
	// never leaves a half-unpacked program that looks complete.
	tmp, err := os.MkdirTemp(dir, t.Name+"-unpack-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	if _, err := download.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	switch {
	case t.bin == nil:
		err = writeFile(filepath.Join(tmp, t.Name), download, -1, 0o755)
	case strings.HasSuffix(url, ".zip"):
		err = unzip(download, tmp)
	default:
		err = untar(download, tmp)
	}
	if err != nil {
		return "", fmt.Errorf("%s: unpacking %s: %w", t.Name, url, err)
	}
	if !exists(filepath.Join(tmp, filepath.FromSlash(file))) {
		return "", fmt.Errorf("%s: %s holds no %s", t.Name, url, file)
	}
	if err := os.WriteFile(filepath.Join(tmp, ".complete"), nil, 0o644); err != nil {
		return "", err
	}
	if err := os.RemoveAll(root); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(root), 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, root); err != nil {
		return "", err
	}
	return bin, nil
}

// Install makes sure each tool is under dir and links it by name in
// dir/bin, which it returns: one folder to put on PATH, whatever versions
// are pinned.
func Install(ctx context.Context, dir string, log io.Writer, tools ...Tool) (string, error) {
	binDir := filepath.Join(dir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return "", err
	}
	for _, t := range tools {
		bin, err := t.Ensure(ctx, dir, log)
		if err != nil {
			return "", err
		}
		target, err := filepath.Rel(binDir, bin)
		if err != nil {
			return "", err
		}
		link := filepath.Join(binDir, t.Name)
		if have, err := os.Readlink(link); err == nil && have == target {
			continue
		}
		if err := os.RemoveAll(link); err != nil {
			return "", err
		}
		if err := os.Symlink(target, link); err != nil {
			return "", err
		}
	}
	return binDir, nil
}

// fetch writes url to w and fails unless its SHA-256 is want.
func fetch(ctx context.Context, url string, w io.Writer, want string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %s", url, res.Status)
	}
	return copyChecked(w, res.Body, want)
}

// copyChecked copies r to w and fails unless what it copied has SHA-256 want.
func copyChecked(w io.Writer, r io.Reader, want string) error {
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(w, h), r); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return fmt.Errorf("the download's SHA-256 is %s, but %s is pinned", got, want)
	}
	return nil
}

// untar unpacks a gzipped tar archive into dir. Only folders and regular
// files are accepted, and no path may leave dir.
func untar(r io.Reader, dir string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var total int64
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.FromSlash(h.Name)
		if !filepath.IsLocal(name) {
			return fmt.Errorf("unsafe path %q", h.Name)
		}
		target := filepath.Join(dir, name)
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if total += h.Size; h.Size < 0 || total > maxUnpacked {
				return errors.New("the archive unpacks to more than expected")
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := writeFile(target, tr, h.Size, os.FileMode(h.Mode)&0o755|0o644); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%q is neither a folder nor a regular file", h.Name)
		}
	}
}

// unzip unpacks a zip archive into dir, by the same rules as untar.
func unzip(f *os.File, dir string) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	zr, err := zip.NewReader(f, info.Size())
	if err != nil {
		return err
	}
	var total uint64
	for _, zf := range zr.File {
		name := filepath.FromSlash(zf.Name)
		if !filepath.IsLocal(name) {
			return fmt.Errorf("unsafe path %q", zf.Name)
		}
		target := filepath.Join(dir, name)
		mode := zf.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case mode.IsRegular():
			if total += zf.UncompressedSize64; total > maxUnpacked {
				return errors.New("the archive unpacks to more than expected")
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			r, err := zf.Open()
			if err != nil {
				return err
			}
			err = writeFile(target, r, int64(zf.UncompressedSize64), mode.Perm()&0o755|0o644)
			r.Close()
			if err != nil {
				return err
			}
		default:
			return fmt.Errorf("%q is neither a folder nor a regular file", zf.Name)
		}
	}
	return nil
}

// writeFile writes size bytes of r to a new file, or all of r when size is
// negative.
func writeFile(path string, r io.Reader, size int64, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if size < 0 {
		_, err = io.Copy(f, r)
	} else {
		_, err = io.CopyN(f, r, size)
	}
	if err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
