package main

import (
	"flag"
	"fmt"
	"os"

	pm "github.com/gudicon/packetor/pkg/pm"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "create":
		createCmd(os.Args[2:])
	case "update":
		updateCmd(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Println(`pm — мини пакетный менеджер

Использование:
  pm create [flags] <packet.(json|yaml)>
  pm update [flags] <packages.(json|yaml)>

Общие флаги:
  -ssh-host string
  -ssh-port int (default 22)
  -ssh-user string
  -ssh-key  string (PEM)
  -ssh-pass string
  -remote-dir string

create:
  -out string (default ./dist)

update:
  -dest string (default .)
`)
}

func createCmd(args []string) {
	fs := flag.NewFlagSet("create", flag.ExitOnError)
	var o pm.CreateOptions
	fs.StringVar(&o.ManifestPath, "-", "", "") // dummy
	fs.StringVar(&o.ManifestPath, "", "", "")  // avoid go vet warning
	fs.StringVar(&o.ManifestPath, "manifest", "", "")
	fs.StringVar(&o.OutDir, "out", "dist", "")
	fs.StringVar(&o.SSH.Host, "ssh-host", "", "")
	fs.IntVar(&o.SSH.Port, "ssh-port", 22, "")
	fs.StringVar(&o.SSH.User, "ssh-user", "", "")
	fs.StringVar(&o.SSH.KeyPath, "ssh-key", "", "")
	fs.StringVar(&o.SSH.Pass, "ssh-pass", "", "")
	fs.StringVar(&o.RemoteDir, "remote-dir", "", "")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "missing manifest path (packet.json|yaml)")
		os.Exit(2)
	}
	o.ManifestPath = fs.Arg(0)

	if err := pm.Create(o); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}

func updateCmd(args []string) {
	fs := flag.NewFlagSet("update", flag.ExitOnError)
	var o pm.UpdateOptions
	fs.StringVar(&o.ManifestPath, "manifest", "", "")
	fs.StringVar(&o.Dest, "dest", ".", "")
	fs.StringVar(&o.SSH.Host, "ssh-host", "", "")
	fs.IntVar(&o.SSH.Port, "ssh-port", 22, "")
	fs.StringVar(&o.SSH.User, "ssh-user", "", "")
	fs.StringVar(&o.SSH.KeyPath, "ssh-key", "", "")
	fs.StringVar(&o.SSH.Pass, "ssh-pass", "", "")
	fs.StringVar(&o.RemoteDir, "remote-dir", "", "")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "missing packages manifest path")
		os.Exit(2)
	}
	o.ManifestPath = fs.Arg(0)

	if err := pm.Update(o); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}
