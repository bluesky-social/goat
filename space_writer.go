package main

import (
	"context"
	"fmt"

	comatproto "github.com/bluesky-social/indigo/api/atproto"
	"github.com/bluesky-social/indigo/atproto/syntax"
	"tangled.org/bnewbold.net/cobalt/atspace"

	"github.com/urfave/cli/v3"
)

var cmdSpaceWriter = &cli.Command{
	Name:  "writer",
	Usage: "commands for space writer set",
	Flags: []cli.Flag{},
	Commands: []*cli.Command{
		&cli.Command{
			Name:      "list",
			Aliases: []string{"ls"},
			Usage:     "list all space repos for given space",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
			},
			Flags:     []cli.Flag{},
			Action:    runSpaceWriterList,
		},
	},
}

func runSpaceWriterList(ctx context.Context, cmd *cli.Command) error {
	dir := configDirectory(cmd.String("plc-host"))

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}

	client, err := loadAuthClient(ctx, cmd)
	if err == ErrNoAuthSession {
		return fmt.Errorf("PDS auth required, but not logged in")
	} else if err != nil {
		return err
	}
	sc, err := atspace.NewSpaceClient(ctx, dir, client, space)
	if err != nil {
		return fmt.Errorf("establishing space session: %w", err)
	}

	cursor := ""
	for {
		// ctx, c, cursor string, limit int64, space string
		resp, err := comatproto.SpaceListWriters(ctx, sc.SpaceHostClient, cursor, int64(100), space.String())
		if err != nil {
			return err
		}
		for _, entry := range resp.Repos {
			if entry.SpaceDefs_RepoRemoved != nil {
				repo := entry.SpaceDefs_RepoRemoved
				fmt.Printf("%s\t%s\t-\t-\n", repo.Repo, repo.SpaceRev)
			} else if entry.SpaceDefs_RepoWrite != nil {
				repo := entry.SpaceDefs_RepoWrite
				fmt.Printf("%s\t%s\t%s\t%x\n", repo.Repo, repo.SpaceRev, repo.RepoRev, repo.Data)
			}
		}
		if resp.Cursor != nil && *resp.Cursor != "" {
			cursor = *resp.Cursor
		} else {
			break
		}
	}

	return nil
}
