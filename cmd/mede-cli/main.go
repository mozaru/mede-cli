package main

import (
	"os"
	"time"

	"github.com/mozaru/mede-cli/internal/interface/cli"
)

var (
	version   = "2.0.0"
	buildTime = ""
)

func main() {
	bt := buildTime
	if bt == "" {
		bt = time.Now().Format("2006.0102.1504")
	}
	os.Exit(cli.Execute(version, bt))
}
