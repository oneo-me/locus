// Command legacy-update writes the update files that copies of Locus 0.2026.1
// read, whose updater predates NSGo's: a signed archive of the app and a
// manifest for each macOS and Windows target in the output of nsgo build.
//
//	go run ./cmd/legacy-update -packages <output> -notes <file> cmd/locus/nsgo.yaml
//
// Linux has none. That updater would leave the old GTK 3 executable in place
// beside the new one and start it again.
package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// targets maps nsgo build's targets to the names 0.2026.1 asks for.
var targets = map[string]string{
	"macos_arm64":   "darwin-arm64",
	"macos_x64":     "darwin-amd64",
	"windows_x64":   "windows-amd64",
	"windows_arm64": "windows-arm64",
}

// manifest is update-<target>.json. Signature is the Ed25519 signature of the
// archive's SHA-256 digest, in base64.
type manifest struct {
	Version   string `json:"version"`
	Notes     string `json:"notes,omitempty"`
	Date      string `json:"date"`
	URL       string `json:"url"`
	Size      int64  `json:"size"`
	Signature string `json:"signature"`
}

// project is what the files need of nsgo.yaml.
type project struct {
	Name    string
	Version string
	Release struct{ GitHub string }
	Updates struct{ Key string }
}

func main() {
	log.SetFlags(0)
	packages := flag.String("packages", "", "output directory of nsgo build; the files go to its releases/")
	notes := flag.String("notes", "", "file with the release notes")
	flag.Parse()
	if *packages == "" || flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*packages, *notes, flag.Arg(0), os.Getenv("NSGO_UPDATES_KEY")); err != nil {
		log.Fatal("legacy-update: ", err)
	}
}

func run(packages, notesFile, config, secret string) error {
	data, err := os.ReadFile(config)
	if err != nil {
		return err
	}
	var p project
	if err := yaml.Unmarshal(data, &p); err != nil {
		return err
	}
	key, err := signingKey(secret, p.Updates.Key)
	if err != nil {
		return err
	}
	var notes []byte
	if notesFile != "" {
		if notes, err = os.ReadFile(notesFile); err != nil {
			return err
		}
	}
	releases := filepath.Join(packages, "releases")
	written := 0
	for target, legacy := range targets {
		app := filepath.Join(packages, fmt.Sprintf("%s-%s-%s", p.Name, p.Version, target))
		if _, err := os.Stat(app); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		name := "update-" + legacy + ".tar.gz"
		size, digest, err := archive(filepath.Join(releases, name), app)
		if err != nil {
			return err
		}
		out, err := json.MarshalIndent(manifest{
			Version:   p.Version,
			Notes:     strings.TrimSpace(string(notes)),
			Date:      time.Now().UTC().Format(time.RFC3339),
			URL:       fmt.Sprintf("https://github.com/%s/releases/download/v%s/%s", p.Release.GitHub, p.Version, name),
			Size:      size,
			Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, digest)),
		}, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(releases, "update-"+legacy+".json"), append(out, '\n'), 0o644); err != nil {
			return err
		}
		written++
	}
	if written == 0 {
		return fmt.Errorf("no macOS or Windows build of %s %s in %s", p.Name, p.Version, packages)
	}
	return nil
}

// signingKey is the key NSGO_UPDATES_KEY holds, which must match the public
// key installed copies trust.
func signingKey(secret, public string) (ed25519.PrivateKey, error) {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(secret))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("NSGO_UPDATES_KEY is not the base64 of a 32-byte Ed25519 key")
	}
	key := ed25519.NewKeyFromSeed(seed)
	if base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)) != public {
		return nil, errors.New("NSGO_UPDATES_KEY does not match updates.key")
	}
	return key, nil
}

// archive writes the contents of dir to path as a tar.gz, and returns its size
// and SHA-256 digest.
func archive(path, dir string) (size int64, digest []byte, err error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, nil, err
	}
	defer f.Close()
	sum := sha256.New()
	gz := gzip.NewWriter(io.MultiWriter(f, sum))
	tw := tar.NewWriter(gz)
	if err := tw.AddFS(os.DirFS(dir)); err != nil {
		return 0, nil, err
	}
	if err := errors.Join(tw.Close(), gz.Close()); err != nil {
		return 0, nil, err
	}
	info, err := f.Stat()
	if err != nil {
		return 0, nil, err
	}
	return info.Size(), sum.Sum(nil), f.Close()
}
