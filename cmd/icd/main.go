package main

import (
	"os"

	"github.com/sawirricardo/icdcli/internal/icdcli"
)

func main() {
	os.Exit(icdcli.Main(os.Args[1:], os.Stdout, os.Stderr))
}
