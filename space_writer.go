package main

import (
	"context"
	"fmt"

	comatproto "github.com/bluesky-social/indigo/api/atproto"
	"github.com/bluesky-social/indigo/atproto/syntax"
	"tangled.org/bnewbold.net/cobalt/atspace"

	"github.com/urfave/cli/v3"
)

var cmdSpaceWriters = &cli.Command{
	Name:  "writers",
	Usage: "commands for space writer set",
	Flags: []cli.Flag{},
	Commands: []*cli.Command{
		&cli.Command{
			Name:    "list",
			Aliases: []string{"ls"},
			Usage:   "list writer set (space repos) for given space",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
			},
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:  "since",
					Usage: "only list writers with revision after this TID",
				},
				&cli.BoolFlag{
					Name:  "json",
					Usage: "output as JSON lines (not table)",
				},
				&cli.BoolFlag{
					Name:  "public",
					Usage: "fetch as a public space (no delegation token) even if session available",
				},
			},
			Action: runSpaceWritersList,
		},
		&cli.Command{
			Name:    "remove",
			Aliases: []string{"rm"},
			Usage:   "remove a writer for a given space",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
				&cli.StringArg{
					Name:     "repo",
					Required: true,
				},
			},
			Action: runSpaceWritersRemove,
		},
	},
}

func runSpaceWritersList(ctx context.Context, cmd *cli.Command) error {
	dir := configDirectory(cmd.String("plc-host"))

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}
	since := cmd.String("since")
	if since != "" {
		_, err := syntax.ParseTID(since)
		if err != nil {
			return fmt.Errorf("invalid 'since' TID: %w", err)
		}
	}

	pdsClient, err := maybePDSClient(ctx, cmd)
	if err != nil {
		return err
	}
	opts := []atspace.SpaceClientOption{
		atspace.WithDirectory(dir),
		atspace.WithUserAgent(userAgentString()),
	}
	if pdsClient != nil {
		opts = append(opts, atspace.WithAccount(pdsClient.APIClient))
	}
	sc, err := atspace.NewSpaceClient(ctx, space, opts...)
	if err != nil {
		return fmt.Errorf("establishing space session: %w", err)
	}

	cursor := since
	for {
		// ctx, c, cursor string, limit int64, space string
		resp, err := comatproto.SpaceListWriters(ctx, sc.SpaceHostClient, cursor, int64(100), space.String())
		if err != nil {
			return err
		}
		for _, entry := range resp.Repos {
			if entry.SpaceDefs_RepoRemoved != nil {
				repo := entry.SpaceDefs_RepoRemoved
				if cmd.Bool("json") {
					if err := printLineJSON(repo); err != nil {
						return err
					}
				} else {
					fmt.Printf("%s\t%s\t-\t-\n", repo.Repo, repo.SpaceRev)
				}
			} else if entry.SpaceDefs_RepoWrite != nil {
				repo := entry.SpaceDefs_RepoWrite
				if cmd.Bool("json") {
					if err := printLineJSON(repo); err != nil {
						return err
					}
				} else {
					fmt.Printf("%s\t%s\t%s\t%x\n", repo.Repo, repo.SpaceRev, repo.RepoRev, repo.Data)
				}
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

func runSpaceWritersRemove(ctx context.Context, cmd *cli.Command) error {

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}
	did, err := resolveToDID(ctx, cmd, cmd.StringArg("repo"))
	if err != nil {
		return err
	}

	client, err := loadAuthClient(ctx, cmd)
	if err == ErrNoAuthSession {
		return fmt.Errorf("PDS auth required, but not logged in")
	} else if err != nil {
		return err
	}

	err = comatproto.SpaceRemoveWriter(ctx, client, &comatproto.SpaceRemoveWriter_Input{
		Space: space.String(),
		Repo:  did.String(),
	})
	if err != nil {
		return err
	}

	fmt.Println("success")
	return nil
}
