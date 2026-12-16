package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	defaultPlatforms            = "linux/amd64,linux/arm64,darwin/amd64,darwin/arm64,windows/amd64,windows/arm64"
	manifestFileName            = "hyla-plugin.toml"
	repoSlug                    = "smallnest/hyla-plugins"
	maxPackageFiles             = 4096
	maxPackageSingleFileBytes   = 64 << 20  // 64 MiB
	maxPackageUncompressedBytes = 128 << 20 // 128 MiB
)

type targetPlatform struct {
	OS   string
	Arch string
}

type binTarget struct {
	RelPath string
	GoPkg   string
}

type hostProcessSpec struct {
	Command []string `toml:"command"`
}

type permissionsSpec struct {
	Scopes []string `toml:"scopes"`
}

type pluginManifest struct {
	APIVersion  int              `toml:"api_version"`
	ID          string           `toml:"id"`
	Name        string           `toml:"name"`
	Version     string           `toml:"version"`
	Homepage    string           `toml:"homepage"`
	Permissions permissionsSpec  `toml:"permissions"`
	App         *hostProcessSpec `toml:"app"`
	Daemon      *hostProcessSpec `toml:"daemon"`
}

type pluginTarget struct {
	Name     string
	Dir      string
	Manifest *pluginManifest
	Binaries []binTarget
	IsGo     bool
}

type marketCatalog struct {
	Version int            `json:"version"`
	Plugins []marketPlugin `json:"plugins"`
}

type marketPlugin struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Homepage    string   `json:"homepage"`
	Version     string   `json:"version"`
	Permissions []string `json:"permissions"`
	DownloadURL string   `json:"download_url"`
	SHA256URL   string   `json:"sha256_url"`
}

func main() {
	pluginsDir := flag.String("plugins-dir", "plugins", "directory containing first-party plugin subdirectories")
	outDir := flag.String("out", "build/plugins", "output directory for packed .hylapkg and .sha256 files")
	platformsFlag := flag.String("platforms", defaultPlatforms, "comma-separated os/arch target platforms")
	listAssetsOnly := flag.Bool("list-assets", false, "print expected release asset filenames and exit")
	verifyMarketPath := flag.String("verify-market", "", "verify plugin_market.json against plugin manifests and exit")
	flag.Parse()

	platforms, err := parsePlatforms(*platformsFlag)
	if err != nil {
		fail(err)
	}
	targets, err := discoverPlugins(*pluginsDir)
	if err != nil {
		fail(err)
	}
	if len(targets) == 0 {
		fail(fmt.Errorf("no plugins found under %s", *pluginsDir))
	}

	if *verifyMarketPath != "" {
		if err := verifyMarket(*verifyMarketPath, targets, platforms); err != nil {
			fail(err)
		}
		fmt.Printf("Verified %s (%d plugins)\n", *verifyMarketPath, len(targets))
		return
	}

	if *listAssetsOnly {
		for _, a := range expectedAssets(targets, platforms) {
			fmt.Println(a)
		}
		return
	}

	if err := buildPlugins(targets, platforms, *outDir); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "build-plugins:", err)
	os.Exit(1)
}

func parsePlatforms(raw string) ([]targetPlatform, error) {
	var out []targetPlatform
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		goos, goarch, ok := strings.Cut(part, "/")
		if !ok || strings.TrimSpace(goos) == "" || strings.TrimSpace(goarch) == "" {
			return nil, fmt.Errorf("invalid platform %q (want os/arch)", part)
		}
		out = append(out, targetPlatform{
			OS:   strings.TrimSpace(goos),
			Arch: strings.TrimSpace(goarch),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no platforms specified")
	}
	return out, nil
}

func loadManifest(dir string) (*pluginManifest, error) {
	b, err := os.ReadFile(filepath.Join(dir, manifestFileName))
	if err != nil {
		return nil, err
	}
	var m pluginManifest
	if _, err := toml.Decode(string(b), &m); err != nil {
		return nil, fmt.Errorf("parse %s: %w", manifestFileName, err)
	}
	if m.APIVersion != 1 {
		return nil, fmt.Errorf("unsupported api_version %d (want 1)", m.APIVersion)
	}
	if strings.TrimSpace(m.ID) == "" || !strings.Contains(m.ID, ".") {
		return nil, fmt.Errorf("invalid plugin id %q", m.ID)
	}
	if strings.TrimSpace(m.Name) == "" {
		return nil, fmt.Errorf("plugin %q: missing name", m.ID)
	}
	if strings.TrimSpace(m.Version) == "" {
		return nil, fmt.Errorf("plugin %q: missing version", m.ID)
	}
	return &m, nil
}

func validateRelPath(raw string) (string, error) {
	if raw == "" || strings.ContainsRune(raw, 0) || strings.Contains(raw, `\`) {
		return "", fmt.Errorf("invalid relative path %q", raw)
	}
	if strings.HasPrefix(raw, "/") || (len(raw) >= 2 && raw[1] == ':') {
		return "", fmt.Errorf("absolute path not allowed: %q", raw)
	}
	cleaned := path.Clean(strings.TrimPrefix(raw, "./"))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.Contains(cleaned, "/../") {
		return "", fmt.Errorf("path traversal not allowed: %q", raw)
	}
	return cleaned, nil
}

func discoverPlugins(pluginsDir string) ([]pluginTarget, error) {
	entries, err := os.ReadDir(pluginsDir)
	if err != nil {
		return nil, fmt.Errorf("read plugins dir %s: %w", pluginsDir, err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

	var targets []pluginTarget
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		dir := filepath.Join(pluginsDir, ent.Name())
		manifestPath := filepath.Join(dir, manifestFileName)
		if st, err := os.Stat(manifestPath); err != nil || st.IsDir() {
			continue
		}
		m, err := loadManifest(dir)
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", dir, err)
		}
		bins, isGo, err := pluginBinTargets(dir, m)
		if err != nil {
			return nil, fmt.Errorf("inspect %s: %w", dir, err)
		}
		targets = append(targets, pluginTarget{
			Name:     ent.Name(),
			Dir:      dir,
			Manifest: m,
			Binaries: bins,
			IsGo:     isGo,
		})
	}
	return targets, nil
}

func pluginBinTargets(dir string, m *pluginManifest) ([]binTarget, bool, error) {
	goModInfo, err := os.Stat(filepath.Join(dir, "go.mod"))
	hasGoMod := err == nil && !goModInfo.IsDir()
	if !hasGoMod {
		return nil, false, nil
	}

	seen := map[string]bool{}
	var bins []binTarget
	for _, spec := range []*hostProcessSpec{m.App, m.Daemon} {
		if spec == nil || len(spec.Command) == 0 {
			continue
		}
		cmd0 := spec.Command[0]
		if filepath.IsAbs(cmd0) || !strings.ContainsRune(cmd0, '/') {
			continue
		}
		rel, err := validateRelPath(cmd0)
		if err != nil {
			return nil, false, err
		}
		if seen[rel] {
			continue
		}
		seen[rel] = true
		pkg := "."
		if st, err := os.Stat(filepath.Join(dir, "cmd", filepath.Base(rel))); err == nil && st.IsDir() {
			pkg = "./cmd/" + filepath.Base(rel)
		}
		bins = append(bins, binTarget{RelPath: rel, GoPkg: pkg})
	}
	return bins, len(bins) > 0, nil
}

func archiveBaseName(m *pluginManifest, plat *targetPlatform) string {
	if plat == nil {
		return fmt.Sprintf("%s-%s.hylapkg", m.ID, m.Version)
	}
	return fmt.Sprintf("%s-%s-%s-%s.hylapkg", m.ID, m.Version, plat.OS, plat.Arch)
}

func expectedAssets(targets []pluginTarget, platforms []targetPlatform) []string {
	var assets []string
	for _, pt := range targets {
		if !pt.IsGo {
			name := archiveBaseName(pt.Manifest, nil)
			assets = append(assets, name, name+".sha256")
			continue
		}
		for i := range platforms {
			name := archiveBaseName(pt.Manifest, &platforms[i])
			assets = append(assets, name, name+".sha256")
		}
	}
	sort.Strings(assets)
	return assets
}

func verifyMarket(marketPath string, targets []pluginTarget, platforms []targetPlatform) error {
	raw, err := os.ReadFile(marketPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", marketPath, err)
	}
	var cat marketCatalog
	if err := json.Unmarshal(raw, &cat); err != nil {
		return fmt.Errorf("parse %s: %w", marketPath, err)
	}
	if cat.Version != 1 {
		return fmt.Errorf("%s: unsupported version %d (want 1)", marketPath, cat.Version)
	}

	byID := make(map[string]marketPlugin, len(cat.Plugins))
	for _, p := range cat.Plugins {
		if p.ID == "" {
			return fmt.Errorf("%s: entry with empty id", marketPath)
		}
		if _, dup := byID[p.ID]; dup {
			return fmt.Errorf("%s: duplicate plugin id %q", marketPath, p.ID)
		}
		byID[p.ID] = p
	}

	targetByID := make(map[string]pluginTarget, len(targets))
	for _, pt := range targets {
		targetByID[pt.Manifest.ID] = pt
		mp, ok := byID[pt.Manifest.ID]
		if !ok {
			return fmt.Errorf("%s missing plugin %s (%s)", marketPath, pt.Manifest.ID, pt.Name)
		}
		if mp.Version != pt.Manifest.Version {
			return fmt.Errorf("%s: %s version=%q, manifest version=%q", marketPath, pt.Name, mp.Version, pt.Manifest.Version)
		}
		if !slices.Equal(mp.Permissions, pt.Manifest.Permissions.Scopes) {
			return fmt.Errorf("%s: %s permissions=%v, manifest permissions=%v", marketPath, pt.Name, mp.Permissions, pt.Manifest.Permissions.Scopes)
		}
		wantHomepage := "https://github.com/" + repoSlug + "/tree/master/plugins/" + pt.Name
		if mp.Homepage != wantHomepage {
			return fmt.Errorf("%s: %s homepage=%q, want %q", marketPath, pt.Name, mp.Homepage, wantHomepage)
		}
		if pt.Manifest.Homepage != wantHomepage {
			return fmt.Errorf("%s/%s: manifest homepage=%q, want %q", pt.Name, manifestFileName, pt.Manifest.Homepage, wantHomepage)
		}
		for _, plat := range platforms {
			var wantArchive string
			if pt.IsGo {
				wantArchive = archiveBaseName(pt.Manifest, &plat)
			} else {
				wantArchive = archiveBaseName(pt.Manifest, nil)
			}
			wantURL := "https://github.com/" + repoSlug + "/releases/latest/download/" + wantArchive
			gotURL := expandPlaceholders(mp.DownloadURL, mp.ID, mp.Version, plat.OS, plat.Arch)
			if gotURL != wantURL {
				return fmt.Errorf("%s: %s (%s/%s) download_url=%q, want %q", marketPath, pt.Name, plat.OS, plat.Arch, gotURL, wantURL)
			}
			if _, err := url.ParseRequestURI(gotURL); err != nil {
				return fmt.Errorf("%s: %s invalid download_url %q: %w", marketPath, pt.Name, gotURL, err)
			}
			wantSHA := wantURL + ".sha256"
			gotSHA := expandPlaceholders(mp.SHA256URL, mp.ID, mp.Version, plat.OS, plat.Arch)
			if gotSHA != wantSHA {
				return fmt.Errorf("%s: %s (%s/%s) sha256_url=%q, want %q", marketPath, pt.Name, plat.OS, plat.Arch, gotSHA, wantSHA)
			}
		}
	}

	for id := range byID {
		if _, ok := targetByID[id]; !ok {
			return fmt.Errorf("%s lists unknown plugin %s not found under plugins/", marketPath, id)
		}
	}
	return nil
}

func expandPlaceholders(raw, id, version, goos, goarch string) string {
	r := strings.NewReplacer(
		"{id}", id,
		"{version}", version,
		"{os}", goos,
		"{arch}", goarch,
	)
	return strings.TrimSpace(r.Replace(raw))
}

func buildPlugins(targets []pluginTarget, platforms []targetPlatform, outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create output dir %s: %w", outDir, err)
	}
	for _, pt := range targets {
		if !pt.IsGo {
			if err := buildAndPackTarget(pt, nil, outDir); err != nil {
				return err
			}
			continue
		}
		for i := range platforms {
			plat := platforms[i]
			if err := buildAndPackTarget(pt, &plat, outDir); err != nil {
				return err
			}
		}
	}
	return nil
}

func buildAndPackTarget(pt pluginTarget, plat *targetPlatform, outDir string) error {
	workDir, err := os.MkdirTemp("", "hyla-plugin-build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(workDir)

	stageDir := filepath.Join(workDir, "stage")
	if err := stageRuntimeFiles(pt.Dir, stageDir); err != nil {
		return fmt.Errorf("stage %s: %w", pt.Name, err)
	}

	var expectedBins []string
	if pt.IsGo && plat != nil {
		for _, bin := range pt.Binaries {
			relOut := bin.RelPath
			if plat.OS == "windows" && !strings.HasSuffix(strings.ToLower(relOut), ".exe") {
				relOut += ".exe"
			}
			outBin := filepath.Join(stageDir, filepath.FromSlash(relOut))
			if err := os.MkdirAll(filepath.Dir(outBin), 0o755); err != nil {
				return err
			}
			fmt.Printf("Building %s (%s v%s) for %s/%s\n", pt.Name, pt.Manifest.ID, pt.Manifest.Version, plat.OS, plat.Arch)
			ldflags := "-s -w -X main.pluginVersion=" + pt.Manifest.Version
			cmd := exec.Command("go", "build", "-trimpath", "-ldflags", ldflags, "-o", outBin, bin.GoPkg)
			cmd.Dir = pt.Dir
			cmd.Env = append(os.Environ(),
				"CGO_ENABLED=0",
				"GOOS="+plat.OS,
				"GOARCH="+plat.Arch,
			)
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("go build %s (%s/%s): %w\n%s", pt.Name, plat.OS, plat.Arch, err, strings.TrimSpace(string(out)))
			}
			if err := os.Chmod(outBin, 0o755); err != nil {
				return err
			}
			expectedBins = append(expectedBins, relOut)
		}
	} else {
		fmt.Printf("Packing %s (%s v%s)\n", pt.Name, pt.Manifest.ID, pt.Manifest.Version)
	}

	archiveName := archiveBaseName(pt.Manifest, plat)
	outArchive := filepath.Join(outDir, archiveName)
	files, totalBytes, sum, err := packArchive(stageDir, outArchive)
	if err != nil {
		return fmt.Errorf("pack %s: %w", archiveName, err)
	}

	sumLine := fmt.Sprintf("%s  %s\n", sum, filepath.Base(outArchive))
	if err := os.WriteFile(outArchive+".sha256", []byte(sumLine), 0o644); err != nil {
		return err
	}

	if err := verifyArchive(outArchive, pt.Manifest, expectedBins, plat != nil && plat.OS != "windows"); err != nil {
		return fmt.Errorf("verify %s: %w", archiveName, err)
	}
	fmt.Printf("Packed %s (%d files, %d bytes, sha256=%s)\n", archiveName, files, totalBytes, sum[:12])
	return nil
}

func packArchive(srcDir, outPath string) (files int, totalBytes int64, shaHex string, err error) {
	if err := ensureNoSymlinks(srcDir); err != nil {
		return 0, 0, "", err
	}
	absSrc, err := filepath.Abs(srcDir)
	if err != nil {
		return 0, 0, "", err
	}
	absOut, err := filepath.Abs(outPath)
	if err != nil {
		return 0, 0, "", err
	}
	if err := os.MkdirAll(filepath.Dir(absOut), 0o755); err != nil {
		return 0, 0, "", err
	}

	tmp, err := os.CreateTemp(filepath.Dir(absOut), ".pack-*")
	if err != nil {
		return 0, 0, "", err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	zw := zip.NewWriter(tmp)
	err = filepath.WalkDir(absSrc, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == absSrc || p == absOut {
			return nil
		}
		name := d.Name()
		if name == ".git" || name == ".DS_Store" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("cannot pack symlink %s", p)
		}
		relOS, err := filepath.Rel(absSrc, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		files++
		if files > maxPackageFiles {
			return fmt.Errorf("package exceeds maximum file count (%d)", maxPackageFiles)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > maxPackageSingleFileBytes {
			return fmt.Errorf("%s exceeds single file size limit (%d bytes)", relOS, maxPackageSingleFileBytes)
		}
		totalBytes += info.Size()
		if totalBytes > maxPackageUncompressedBytes {
			return fmt.Errorf("total package size exceeds limit (%d bytes)", maxPackageUncompressedBytes)
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(relOS)
		hdr.Method = zip.Deflate
		hdr.SetMode(info.Mode())
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(w, f)
		_ = f.Close()
		return copyErr
	})
	if err != nil {
		_ = zw.Close()
		return 0, 0, "", err
	}
	if err := zw.Close(); err != nil {
		return 0, 0, "", err
	}
	if err := tmp.Close(); err != nil {
		return 0, 0, "", err
	}
	if err := os.Rename(tmpPath, absOut); err != nil {
		return 0, 0, "", err
	}
	cleanup = false

	sum, err := sha256File(absOut)
	if err != nil {
		return 0, 0, "", err
	}
	return files, totalBytes, sum, nil
}

func verifyArchive(archivePath string, wantManifest *pluginManifest, expectedBins []string, requireExec bool) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer zr.Close()
	if len(zr.File) == 0 {
		return errors.New("empty archive")
	}
	if len(zr.File) > maxPackageFiles {
		return fmt.Errorf("archive has %d entries (max %d)", len(zr.File), maxPackageFiles)
	}

	byName := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		if f.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("forbidden symlink %q", f.Name)
		}
		byName[f.Name] = f
	}

	mfEntry, ok := byName[manifestFileName]
	if !ok {
		return fmt.Errorf("missing root %s", manifestFileName)
	}
	rc, err := mfEntry.Open()
	if err != nil {
		return err
	}
	mfBytes, err := io.ReadAll(io.LimitReader(rc, (1<<20)+1))
	_ = rc.Close()
	if err != nil {
		return err
	}
	var got pluginManifest
	if _, err := toml.Decode(string(mfBytes), &got); err != nil {
		return fmt.Errorf("invalid %s in archive: %w", manifestFileName, err)
	}
	if got.ID != wantManifest.ID || got.Version != wantManifest.Version {
		return fmt.Errorf("archive manifest (%s %s) != expected (%s %s)", got.ID, got.Version, wantManifest.ID, wantManifest.Version)
	}

	for _, relBin := range expectedBins {
		zf, ok := byName[relBin]
		if !ok || zf.FileInfo().IsDir() || zf.UncompressedSize64 == 0 {
			return fmt.Errorf("missing or empty binary %s", relBin)
		}
		if requireExec && zf.Mode()&0o111 == 0 {
			return fmt.Errorf("binary %s missing executable mode bit (mode=%v)", relBin, zf.Mode())
		}
	}
	return nil
}

func ensureNoSymlinks(root string) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symlinks are forbidden in plugins: %s", p)
		}
		info, lerr := os.Lstat(p)
		if lerr != nil {
			return lerr
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symlinks are forbidden in plugins: %s", p)
		}
		return nil
	})
}

func sha256File(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func stageRuntimeFiles(srcDir, dstDir string) error {
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	return filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relOS, err := filepath.Rel(srcDir, p)
		if err != nil {
			return err
		}
		if relOS == "." {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symlinks are forbidden in plugins: %s", relOS)
		}

		relSlash := filepath.ToSlash(relOS)
		name := d.Name()
		if d.IsDir() {
			if relSlash == "bin" || name == ".git" || name == "node_modules" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dstDir, relOS), 0o755)
		}

		if shouldSkipRuntimeFile(name) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return copyFile(p, filepath.Join(dstDir, relOS), info.Mode().Perm())
	})
}

func shouldSkipRuntimeFile(name string) bool {
	switch name {
	case ".DS_Store", "go.mod", "go.sum", "go.work", "go.work.sum":
		return true
	}
	return strings.HasSuffix(name, ".go") ||
		strings.HasSuffix(name, ".hylapkg") ||
		strings.HasSuffix(name, ".hylapkg.sha256")
}

func copyFile(src, dst string, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if mode == 0 {
		mode = 0o644
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
