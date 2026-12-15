package main

import (
	"context"
	"fmt"
	"os"

	_ "github.com/joho/godotenv/autoload"

	"github.com/earthboundkid/versioninfo/v2"
	"github.com/urfave/cli/v3"
)

// this can be set at build time with: -ldflags="-X 'main.version=X.Y.Z'"
var version string

func main() {
	if err := run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(-1)
	}
}

func run(args []string) error {

	cmdVersion := versioninfo.Short()
	if version != "" {
		cmdVersion = version
	}

	app := cli.Command{
		Name:    "goat",
		Usage:   "Go AT protocol CLI tool",
		Version: cmdVersion,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "log-level",
				Usage:   "log verbosity level (eg: warn, info, debug)",
				Sources: cli.EnvVars("GOAT_LOG_LEVEL", "GO_LOG_LEVEL", "LOG_LEVEL"),
			},
			&cli.StringFlag{
				Name:    "plc-host",
				Usage:   "method, hostname, and port of PLC directory",
				Value:   "https://plc.directory",
				Sources: cli.EnvVars("ATP_PLC_HOST"),
			},
		},
	}
	app.Commands = []*cli.Command{
		cmdGet,
		cmdRecordList,
		cmdFirehose,
		cmdResolve,
		cmdXrpc,
		cmdRepo,
		cmdBlob,
		// TODO: enable spaces support
		//cmdSpace,
		cmdLex,
		cmdAccount,
		cmdPLC,
		cmdBsky,
		cmdRecord,
		cmdSyntax,
		cmdKey,
		cmdCar,
		cmdStar,
		cmdPDS,
		cmdRelay,
	}
	return app.Run(context.Background(), args)
}
