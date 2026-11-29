package diarize

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const version = "0.3.0"

type runtimeAsset struct {
	file string
	sum  string
	zip  bool
}

func Runtime(dir string) (string, error) {
	a := source()
	if a.file == "" {
		return "", errors.New("diarize: no NeMo-Speech.cpp runtime for this platform")
	}
	dest := filepath.Join(dir, "nemotron-runtime")
	lib := filepath.Join(dest, "lib")
	if _, err := os.Stat(filepath.Join(lib, libFile())); err == nil {
		return lib, nil
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}
	url := "https://github.com/NVIDIA/NeMo-Speech.cpp/releases/download/v" + version + "/" + a.file
	archive := filepath.Join(dest, a.file)
	if err := download(url, archive, a.sum); err != nil {
		return "", err
	}
	defer os.Remove(archive)
	if err := os.MkdirAll(lib, 0o755); err != nil {
		return "", err
	}
	var err error
	if a.zip {
		err = unzip(archive, lib)
	} else {
		err = untar(archive, lib)
	}
	if err != nil {
		return "", err
	}
	return lib, nil
}

func download(url, path, sum string) error {
	resp, err := (&http.Client{Timeout: 30 * time.Minute}).Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("diarize: %s: %s", url, resp.Status)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, h), resp.Body); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sum {
		return fmt.Errorf("diarize: %s: checksum %s, want %s", url, got, sum)
	}
	return nil
}

func untar(path, dir string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var links [][2]string
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if !strings.Contains(h.Name, "/lib/") || !wanted(h.Name) {
			continue
		}
		switch h.Typeflag {
		case tar.TypeReg:
			if err := write(filepath.Join(dir, filepath.Base(h.Name)), tr); err != nil {
				return err
			}
		case tar.TypeSymlink:
			links = append(links, [2]string{filepath.Base(h.Name), filepath.Base(h.Linkname)})
		}
	}
	for _, l := range links {
		link := filepath.Join(dir, l[0])
		if _, err := os.Stat(link); err == nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, l[1])); err != nil {
			continue
		}
		os.Symlink(l[1], link)
	}
	return nil
}

func unzip(path, dir string) error {
	r, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		if f.FileInfo().IsDir() || !wanted(f.Name) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		err = write(filepath.Join(dir, filepath.Base(f.Name)), rc)
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func write(path string, r io.Reader) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
