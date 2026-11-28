package main

import (
	"context"
	"os"
	"time"

	"github.com/mozaru/mede-cli/internal/interface/cli"
	"github.com/mozaru/mede-cli/internal/interface/mcp"
)

var (
	version   = "2.0.0"
	buildTime = ""
)

func main() {
	cli.MCPServeFunc = func(ctx context.Context, ver, projectRoot string) error {
		srv := mcp.NewServer(ver, projectRoot)
		return srv.Serve(ctx, os.Stdin, os.Stdout)
	}
	bt := buildTime
	if bt == "" {
		bt = time.Now().Format("2006.0102.1504")
	}
	os.Exit(cli.Execute(version, bt))
}
