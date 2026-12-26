package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// put writes a file under dir, with its folders.
func put(t *testing.T, dir, name, content string, mode fs.FileMode) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

// builtRelease lays out the output of nsgo build for targets, with a config
// that trusts a throwaway key.
func builtRelease(t *testing.T, targets ...string) (packages, config, secret string, public ed25519.PublicKey) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	packages = t.TempDir()
	if err := os.Mkdir(filepath.Join(packages, "releases"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, target := range targets {
		app := "Locus-9.0.0-" + target + "/"
		switch {
		case strings.HasPrefix(target, "macos"):
			put(t, packages, app+"Locus.app/Contents/Info.plist", "new", 0o644)
			put(t, packages, app+"Locus.app/Contents/MacOS/Locus", "new", 0o755)
		case strings.HasPrefix(target, "windows"):
			put(t, packages, app+"Locus.exe", "new", 0o755)
		default:
			put(t, packages, app+"Locus", "new", 0o755)
		}
	}
	put(t, packages, "nsgo.yaml", "name: Locus\nversion: 9.0.0\nrelease:\n  github: oneo-dev/locus\nupdates:\n  key: \""+
		base64.StdEncoding.EncodeToString(public)+"\"\n", 0o644)
	put(t, packages, "notes.md", "\n### Added\n\n- Everything.\n", 0o644)
	return packages, filepath.Join(packages, "nsgo.yaml"), base64.StdEncoding.EncodeToString(private.Seed()), public
}

// legacyInstall does what 0.2026.1 does with a release: it reads the manifest
// for target, checks the size and signature of the archive, unpacks it into
// staged, and refuses whatever that updater refuses. Keep it as strict: those
// copies cannot be changed any more.
func legacyInstall(releases, target string, public ed25519.PublicKey, staged string) error {
	data, err := os.ReadFile(filepath.Join(releases, "update-"+target+".json"))
	if err != nil {
		return err
	}
	var m struct {
		Version, URL, Signature string
		Size                    int64
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	base, name := path.Split(m.URL)
	if m.Version != "9.0.0" || base != "https://github.com/oneo-dev/locus/releases/download/v9.0.0/" || len(data) > 1<<20 {
		return errors.New("unexpected manifest: " + string(data))
	}
	archive, err := os.ReadFile(filepath.Join(releases, name))
	if err != nil {
		return err
	}
	if m.Size <= 0 || m.Size > 1<<30 || int64(len(archive)) != m.Size {
		return errors.New("wrong size")
	}
	signature, err := base64.StdEncoding.DecodeString(m.Signature)
	digest := sha256.Sum256(archive)
	if err != nil || !ed25519.Verify(public, digest[:], signature) {
		return errors.New("wrong signature")
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return err
	}
	for tr := tar.NewReader(gz); ; {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := path.Clean(hdr.Name)
		if !fs.ValidPath(name) || name == "." {
			return errors.New("invalid path " + hdr.Name)
		}
		p := filepath.Join(staged, filepath.FromSlash(name))
		switch hdr.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(p, 0o755)
		case tar.TypeReg:
			var content []byte
			if content, err = io.ReadAll(tr); err == nil {
				err = os.WriteFile(p, content, fs.FileMode(hdr.Mode).Perm())
			}
		default:
			err = errors.New("unsupported entry " + hdr.Name)
		}
		if err != nil {
			return err
		}
	}
}

func TestLegacyUpdaterInstallsTheRelease(t *testing.T) {
	packages, config, secret, public := builtRelease(t, "macos_arm64", "macos_x64", "windows_x64", "windows_arm64", "linux_x64")
	if err := run(packages, filepath.Join(packages, "notes.md"), config, secret); err != nil {
		t.Fatal(err)
	}
	releases := filepath.Join(packages, "releases")
	for target, exe := range map[string]string{
		"darwin-arm64":  "Locus.app/Contents/MacOS/Locus",
		"darwin-amd64":  "Locus.app/Contents/MacOS/Locus",
		"windows-amd64": "Locus.exe",
		"windows-arm64": "Locus.exe",
	} {
		staged := t.TempDir()
		if err := legacyInstall(releases, target, public, staged); err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		// On macOS that updater swaps in the archive's only entry, an app bundle.
		entries, err := os.ReadDir(staged)
		if err != nil || len(entries) != 1 || entries[0].Name() != strings.Split(exe, "/")[0] {
			t.Fatalf("%s: unpacked %v %v", target, entries, err)
		}
		// It then starts the executable it was started from again.
		p := filepath.Join(staged, filepath.FromSlash(exe))
		content, err := os.ReadFile(p)
		if err != nil || string(content) != "new" {
			t.Fatalf("%s: %q %v", target, content, err)
		}
		if info, err := os.Stat(p); err != nil || info.Mode().Perm()&0o100 == 0 {
			t.Fatalf("%s: not executable: %v", target, err)
		}
	}
	if found, _ := filepath.Glob(filepath.Join(releases, "update-linux-*")); len(found) != 0 {
		t.Fatalf("Linux files %v", found)
	}

	archive := filepath.Join(releases, "update-darwin-arm64.tar.gz")
	data, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)/2] ^= 1
	if err := os.WriteFile(archive, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := legacyInstall(releases, "darwin-arm64", public, t.TempDir()); err == nil {
		t.Fatal("a changed archive verified")
	}
}

func TestRefusesReleasesNoCopyWouldInstall(t *testing.T) {
	packages, config, secret, _ := builtRelease(t, "macos_arm64")
	_, _, other, _ := builtRelease(t)
	seed, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		t.Fatal(err)
	}
	whole := base64.StdEncoding.EncodeToString(ed25519.NewKeyFromSeed(seed))
	for name, key := range map[string]string{"missing": "", "another": other, "unconverted": whole} {
		if err := run(packages, "", config, key); err == nil {
			t.Errorf("%s key accepted", name)
		}
	}
	linux, config, secret, _ := builtRelease(t, "linux_x64")
	if err := run(linux, "", config, secret); err == nil {
		t.Error("a release without macOS or Windows builds succeeded")
	}
}
