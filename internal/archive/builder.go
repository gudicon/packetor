package archive

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/gudicon/packetor/internal/glob"
	"github.com/gudicon/packetor/internal/model"
)

func BuildArchive(name, version string, files []glob.CollectedFile, outDir string, deps []model.DepSpec) (string, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	fn := fmt.Sprintf("%s-%s.tar.gz", name, version)
	dst := filepath.Join(outDir, fn)
	f, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer f.Close()

	gz := gzip.NewWriter(f)
	defer gz.Close()

	tw := tar.NewWriter(gz)
	defer tw.Close()

	meta := model.ArchiveMeta{Name: name, Version: version, CreatedAt: time.Now().UTC()}
	for _, cf := range files {
		sha, err := fileSHA256(cf.Abs)
		if err != nil {
			return "", err
		}
		meta.Files = append(meta.Files, model.FileMeta{Path: cf.Rel, Size: cf.Info.Size(), SHA256: sha})

		hdr, err := tar.FileInfoHeader(cf.Info, "")
		if err != nil {
			return "", err
		}
		hdr.Name = cf.Rel
		if err := tw.WriteHeader(hdr); err != nil {
			return "", err
		}
		src, err := os.Open(cf.Abs)
		if err != nil {
			return "", err
		}
		if _, err := io.Copy(tw, src); err != nil {
			src.Close()
			return "", err
		}
		src.Close()
	}
	if len(deps) > 0 {
		meta.Dependencies = deps
	}
	if err := addJSON(tw, ".pm/manifest.json", meta); err != nil {
		return "", err
	}
	return dst, nil
}

func addJSON(tw *tar.Writer, name string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	hdr := &tar.Header{Name: filepath.ToSlash(name), Mode: 0o644, Size: int64(len(b)), ModTime: time.Now(), Typeflag: tar.TypeReg}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err = tw.Write(b)
	return err
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
