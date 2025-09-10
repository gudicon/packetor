package pm

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gudicon/packetor/internal/archive"
	"github.com/gudicon/packetor/internal/glob"
	"github.com/gudicon/packetor/internal/manifest"
	"github.com/gudicon/packetor/internal/model"
	"github.com/gudicon/packetor/internal/repo"
	"github.com/gudicon/packetor/internal/version"
)

type SSH = repo.SSHOpts

type CreateOptions struct {
	ManifestPath string
	OutDir       string
	SSH          SSH
	RemoteDir    string
}

type UpdateOptions struct {
	ManifestPath string
	Dest         string
	SSH          SSH
	RemoteDir    string
}

func Create(o CreateOptions) error {
	m, err := manifest.ReadCreateManifest(o.ManifestPath)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}
	deps := append([]model.DepSpec{}, m.Packages...)
	deps = append(deps, m.Packets...)
	files, err := glob.CollectFiles(m.Targets, ".")
	if err != nil {
		return fmt.Errorf("collect files: %w", err)
	}
	if len(files) == 0 {
		return fmt.Errorf("no files matched targets")
	}
	ver := version.NormalizeSemver(m.Ver)
	archivePath, err := archive.BuildArchive(m.Name, ver, files, orDefault(o.OutDir, "dist"), deps)
	if err != nil {
		return fmt.Errorf("build archive: %w", err)
	}
	fmt.Println("✔ Архив создан:", archivePath)
	if o.SSH.Host != "" {
		if o.SSH.User == "" || o.RemoteDir == "" {
			return fmt.Errorf("ssh-user and remote-dir required for upload")
		}
		cli, err := repo.NewSSHClient(o.SSH)
		if err != nil {
			return fmt.Errorf("ssh: %w", err)
		}
		defer cli.Close()
		s, err := repo.NewSFTP(cli)
		if err != nil {
			return fmt.Errorf("sftp: %w", err)
		}
		defer s.Close()
		remotePkgDir := filepath.ToSlash(filepath.Join(o.RemoteDir, m.Name, ver))
		remoteArchive := filepath.ToSlash(filepath.Join(remotePkgDir, filepath.Base(archivePath)))
		if err := repo.UploadFile(s, archivePath, remoteArchive); err != nil {
			return fmt.Errorf("upload: %w", err)
		}
		meta := model.ArchiveMeta{Name: m.Name, Version: ver, CreatedAt: time.Now().UTC(), Dependencies: deps}
		if err := repo.UploadJSON(s, filepath.Join(remotePkgDir, "meta.json"), meta); err != nil {
			return fmt.Errorf("upload meta: %w", err)
		}
		fmt.Printf("✔ Загружено на %s:%s", o.SSH.Host, remoteArchive)
	}
	return nil
}

func Update(o UpdateOptions) error {
	if o.SSH.Host == "" || o.SSH.User == "" || o.RemoteDir == "" {
		return fmt.Errorf("-ssh-host, -ssh-user, -remote-dir are required")
	}
	m, err := manifest.ReadUpdateManifest(o.ManifestPath)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}
	if len(m.Packages) == 0 {
		return fmt.Errorf("no packages requested")
	}
	cli, err := repo.NewSSHClient(o.SSH)
	if err != nil {
		return fmt.Errorf("ssh: %w", err)
	}
	defer cli.Close()
	s, err := repo.NewSFTP(cli)
	if err != nil {
		return fmt.Errorf("sftp: %w", err)
	}
	defer s.Close()
	for _, p := range m.Packages {
		pkgDir := filepath.ToSlash(filepath.Join(o.RemoteDir, p.Name))
		versions, err := repo.ListPackageVersions(s, pkgDir)
		if err != nil {
			return fmt.Errorf("%s: list: %w", p.Name, err)
		}
		chosen, err := repo.PickVersion(versions, p.Ver)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		archiveName := fmt.Sprintf("%s-%s.tar.gz", p.Name, chosen)
		remoteArchive := filepath.ToSlash(filepath.Join(pkgDir, chosen, archiveName))
		tmpDir, err := os.MkdirTemp("", "pm-")
		if err != nil {
			return err
		}
		localArchive := filepath.Join(tmpDir, archiveName)
		fmt.Printf("↓ %s %s -> %s", p.Name, chosen, localArchive)
		if err := repo.DownloadFile(s, remoteArchive, localArchive); err != nil {
			return fmt.Errorf("download: %w", err)
		}
		if err := archive.UntarGz(localArchive, orDefault(o.Dest, ".")); err != nil {
			return fmt.Errorf("extract: %w", err)
		}
		fmt.Printf("✔ Распаковано: %s -> %s", archiveName, orDefault(o.Dest, "."))
	}
	return nil
}

func orDefault[T ~string](v T, def T) T {
	if v == "" {
		return def
	}
	return v
}
