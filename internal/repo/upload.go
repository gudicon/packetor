package repo

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"github.com/pkg/sftp"
)

func UploadFile(s *sftp.Client, localPath, remotePath string) error {
	dir := filepath.Dir(remotePath)
	if err := s.MkdirAll(dir); err != nil {
		return err
	}
	src, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := s.Create(remotePath)
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, src)
	return err
}

func UploadJSON(s *sftp.Client, remotePath string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := s.MkdirAll(filepath.Dir(remotePath)); err != nil {
		return err
	}
	f, err := s.Create(remotePath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(b)
	return err
}
