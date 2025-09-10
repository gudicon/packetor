package repo

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

type SSHOpts struct {
	Host    string
	Port    int
	User    string
	KeyPath string
	Pass    string
}

func NewSSHClient(o SSHOpts) (*ssh.Client, error) {
	if o.Host == "" {
		return nil, errors.New("ssh host is required")
	}
	if o.Port == 0 {
		o.Port = 22
	}
	var auths []ssh.AuthMethod
	if o.KeyPath != "" {
		key, err := os.ReadFile(o.KeyPath)
		if err != nil {
			return nil, fmt.Errorf("read key: %w", err)
		}
		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			return nil, fmt.Errorf("parse key: %w", err)
		}
		auths = append(auths, ssh.PublicKeys(signer))
	}
	if o.Pass != "" {
		auths = append(auths, ssh.Password(o.Pass))
	}
	if len(auths) == 0 {
		return nil, errors.New("either -ssh-key or -ssh-pass must be provided")
	}
	cfg := &ssh.ClientConfig{User: o.User, Auth: auths, HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 15 * time.Second}
	addr := fmt.Sprintf("%s:%d", o.Host, o.Port)
	return ssh.Dial("tcp", addr, cfg)
}

func NewSFTP(client *ssh.Client) (*sftp.Client, error) { return sftp.NewClient(client) }
