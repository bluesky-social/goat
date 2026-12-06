package main

import (
	"context"
	"strings"

	"github.com/urfave/cli/v3"
)

var cmdGet = &cli.Command{
	Name:  "get",
	Usage: "fetch record from the network (global or space)",
	Arguments: []cli.Argument{
		&cli.StringArg{
			Name:     "uri",
			Required: true,
		},
	},
	Action: runGet,
}

func runGet(ctx context.Context, cmd *cli.Command) error {
	uri := cmd.StringArg("uri")
	if strings.HasPrefix(uri, "at:space/") {
		return runSpaceRecordGet(ctx, cmd)
	}
	return runRecordGet(ctx, cmd)
}
