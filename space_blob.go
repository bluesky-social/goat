package main

import (
	"context"
	"fmt"
	"os"

	comatproto "github.com/bluesky-social/indigo/api/atproto"
	"github.com/bluesky-social/indigo/atproto/atclient"
	"github.com/bluesky-social/indigo/atproto/syntax"
	"tangled.org/bnewbold.net/cobalt/atspace"

	"github.com/urfave/cli/v3"
)

var cmdSpaceBlob = &cli.Command{
	Name:  "blob",
	Usage: "commands for media files (blobs) in spaces",
	Flags: []cli.Flag{},
	Commands: []*cli.Command{
		&cli.Command{
			Name:  "download",
			Usage: "download a single space blob",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
				&cli.StringArg{
					Name:     "account",
					Required: true,
				},
				&cli.StringArg{
					Name:     "cid",
					Required: true,
				},
			},
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:    "output",
					Aliases: []string{"o"},
					Usage:   "file path to store blob at",
				},
				&cli.BoolFlag{
					Name:  "public",
					Usage: "fetch as a public space (no delegation token) even if session available",
				},
			},
			Action: runSpaceBlobDownload,
		},
		&cli.Command{
			Name:      "upload",
			Usage:     "upload a file (blob) to PDS",
			ArgsUsage: `<path>`,
			Action:    runBlobUpload,
		},
		&cli.Command{
			Name:    "list",
			Aliases: []string{"ls"},
			Usage:   "list all space blobs for indicated space repo. 'self' is allowed for 'repo' arg.",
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
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:  "public",
					Usage: "fetch as a public space (no delegation token) even if session available",
				},
			},
			Action: runSpaceBlobList,
		},
	},
}

func runSpaceBlobDownload(ctx context.Context, cmd *cli.Command) error {
	dir := configDirectory(cmd.String("plc-host"))

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}
	repo, err := syntax.ParseDID(cmd.StringArg("account"))
	if err != nil {
		return err
	}
	blobCID, err := syntax.ParseCID(cmd.StringArg("cid"))
	if err != nil {
		return err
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

	blobPath := cmd.String("output")
	if blobPath == "" {
		blobPath = blobCID.String()
	}

	fmt.Printf("downloading blob to: %s\n", blobPath)

	if _, err := os.Stat(blobPath); err == nil {
		return fmt.Errorf("file exists: %s", blobPath)
	}
	rdr, err := sc.GetSpaceBlobReader(ctx, repo, blobCID)
	if err != nil {
		return err
	}
	defer rdr.Close()

	outFile, err := os.Create(blobPath)
	if err != nil {
		return err
	}
	defer outFile.Close()
	_, err = outFile.ReadFrom(rdr)

	return err
}

func runSpaceBlobList(ctx context.Context, cmd *cli.Command) error {
	dir := configDirectory(cmd.String("plc-host"))

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}

	pdsClient, err := maybePDSClient(ctx, cmd)
	if err != nil {
		return err
	}

	username := cmd.StringArg("repo")
	var repo syntax.DID
	if username == "self" {
		if pdsClient == nil {
			return fmt.Errorf("use of 'self' requires auth session")
		}
		repo = pdsClient.AccountDID
	} else {
		ident, err := resolveIdent(ctx, cmd, username)
		if err != nil {
			return err
		}
		repo = ident.DID
	}

	var client *atclient.APIClient
	if pdsClient != nil && pdsClient.AccountDID == repo {
		client = pdsClient.APIClient
	} else {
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
		client, _, err = sc.RepoClient(ctx, repo)
		if err != nil {
			return fmt.Errorf("establishing space repo client: %w", err)
		}
	}

	limit := int64(500)
	cursor := ""
	for {
		resp, err := comatproto.SpaceListBlobs(ctx, client, cursor, limit, repo.String(), space.String())
		if err != nil {
			return err
		}
		for _, cidStr := range resp.Cids {
			fmt.Println(cidStr)
		}
		if resp.Cursor != nil && *resp.Cursor != "" {
			cursor = *resp.Cursor
		} else {
			break
		}
	}
	return nil
}
