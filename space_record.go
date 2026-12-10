package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/bluesky-social/indigo/api/agnostic"
	"github.com/bluesky-social/indigo/atproto/atclient"
	"github.com/bluesky-social/indigo/atproto/atdata"
	"github.com/bluesky-social/indigo/atproto/syntax"
	"tangled.org/bnewbold.net/cobalt/atspace"
	"tangled.org/bnewbold.net/cobalt/pdsclient"

	"github.com/urfave/cli/v3"
)

var cmdSpaceRecord = &cli.Command{
	Name:  "record",
	Usage: "commands for space repo records",
	Flags: []cli.Flag{},
	Commands: []*cli.Command{
		&cli.Command{
			Name:  "get",
			Usage: "fetch space record from the network",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "uri",
					Required: true,
				},
			},
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:  "public",
					Usage: "fetch as a public space (no delegation token) even if session available",
				},
			},
			Action: runSpaceRecordGet,
		},
		&cli.Command{
			Name:    "list",
			Aliases: []string{"ls"},
			Usage:   "list all records for a space repo. 'self' is allowed for 'repo' arg.",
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
				&cli.StringFlag{
					Name:    "collection",
					Aliases: []string{"c"},
					Usage:   "only list records from a specific collection",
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
			Action: runSpaceRecordList,
		},
		&cli.Command{
			Name:  "create",
			Usage: "create record from JSON",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
				&cli.StringArg{
					Name:     "file-path",
					Required: true,
				},
			},
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:    "rkey",
					Aliases: []string{"r"},
					Usage:   "record key",
				},
			},
			Action: runSpaceRecordCreate,
		},
		&cli.Command{
			Name:    "update",
			Aliases: []string{"put"},
			Usage:   "replace existing record from JSON",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
				&cli.StringArg{
					Name:     "file-path",
					Required: true,
				},
			},
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:     "rkey",
					Aliases:  []string{"r"},
					Required: true,
					Usage:    "record key",
				},
			},
			Action: runSpaceRecordUpdate,
		},
		&cli.Command{
			Name:  "delete",
			Usage: "delete an existing record",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
				&cli.StringArg{
					Name:     "collection",
					Required: true,
				},
				&cli.StringArg{
					Name:     "rkey",
					Required: true,
				},
			},
			Flags:  []cli.Flag{},
			Action: runSpaceRecordDelete,
		},
	},
}

func runSpaceRecordGet(ctx context.Context, cmd *cli.Command) error {
	dir := configDirectory(cmd.String("plc-host"))

	suri, err := syntax.ParseSpaceURI(cmd.StringArg("uri"))
	if err != nil {
		return fmt.Errorf("not a valid space URI: %v", err)
	}

	pdsClient, err := maybePDSClient(ctx, cmd)
	if err != nil {
		return err
	}

	var record *json.RawMessage
	if pdsClient != nil && pdsClient.AccountDID == suri.Repo() {
		record, _, err = pdsClient.GetSpaceRecord(ctx, suri.SpaceRef(), suri.Collection(), suri.RecordKey())
		if err != nil {
			return err
		}
	} else {
		opts := []atspace.SpaceClientOption{
			atspace.WithDirectory(dir),
			atspace.WithUserAgent(userAgentString()),
		}
		if pdsClient != nil {
			opts = append(opts, atspace.WithAccount(pdsClient.APIClient))
		}
		sc, err := atspace.NewSpaceClient(ctx, suri.SpaceRef(), opts...)
		if err != nil {
			return fmt.Errorf("establishing space session: %w", err)
		}
		record, _, err = sc.GetSpaceRecord(ctx, suri.Repo(), suri.Collection(), suri.RecordKey())
		if err != nil {
			return err
		}
	}

	return printPrettyJSON(record)
}

func runSpaceRecordList(ctx context.Context, cmd *cli.Command) error {
	dir := configDirectory(cmd.String("plc-host"))

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}
	collection := cmd.String("collection")
	if collection != "" {
		_, err := syntax.ParseNSID(collection)
		if err != nil {
			return err
		}
	}
	username := cmd.StringArg("repo")

	pdsClient, err := maybePDSClient(ctx, cmd)
	if err != nil {
		return err
	}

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

	excludeValues := true
	limit := int64(100)
	cursor := ""
	for {
		// ctx, client, collection string, cursor string, excludeValues bool, limit int64, repo string, space string
		resp, err := agnostic.SpaceListRecords(ctx, client, collection, cursor, excludeValues, limit, repo.String(), space.String())
		if err != nil {
			return err
		}
		for _, rec := range resp.Records {
			if cmd.Bool("json") {
				if err := printLineJSON(rec); err != nil {
					return err
				}
			} else {
				fmt.Printf("%s\t%s\t%s\n", rec.Collection, rec.Rkey, rec.Cid)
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

func runSpaceRecordCreate(ctx context.Context, cmd *cli.Command) error {
	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}

	recordPath := cmd.StringArg("file-path")
	if recordPath == "" {
		return fmt.Errorf("need to provide file path or '-' for stdin as an argument")
	}

	client, err := loadAuthClient(ctx, cmd)
	if err == ErrNoAuthSession {
		return fmt.Errorf("auth required, but not logged in")
	} else if err != nil {
		return err
	}
	pc := pdsclient.PDSClient{
		APIClient:  client,
		AccountDID: *client.AccountDID,
	}

	inputReader, err := getFileOrStdin(recordPath)
	if err != nil {
		return err
	}

	recordBytes, err := io.ReadAll(inputReader)
	if err != nil {
		return err
	}

	recordVal, err := atdata.UnmarshalJSON(recordBytes)
	if err != nil {
		return err
	}

	nsidStr, err := atdata.ExtractTypeJSON(recordBytes)
	if err != nil {
		return fmt.Errorf("failed to extract '$type' from record data: %w", err)
	}
	if nsidStr == "" {
		return fmt.Errorf("failed to parse '$type' from record data: empty or undefined")
	}
	nsid, err := syntax.ParseNSID(nsidStr)
	if err != nil {
		return err
	}

	var rkey syntax.RecordKey
	if cmd.String("rkey") != "" {
		rkey, err = syntax.ParseRecordKey(cmd.String("rkey"))
		if err != nil {
			return err
		}
	}

	ruri, rcid, err := pc.CreateSpaceRecord(ctx, space, nsid, rkey, recordVal)
	if err != nil {
		return err
	}

	fmt.Printf("%s\t%s\n", ruri, rcid)
	return nil
}

func runSpaceRecordUpdate(ctx context.Context, cmd *cli.Command) error {
	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}

	recordPath := cmd.StringArg("file-path")
	if recordPath == "" {
		return fmt.Errorf("need to provide file path as an argument")
	}

	client, err := loadAuthClient(ctx, cmd)
	if err == ErrNoAuthSession {
		return fmt.Errorf("auth required, but not logged in")
	} else if err != nil {
		return err
	}
	pc := pdsclient.PDSClient{
		APIClient:  client,
		AccountDID: *client.AccountDID,
	}

	inputReader, err := getFileOrStdin(recordPath)
	if err != nil {
		return err
	}

	recordBytes, err := io.ReadAll(inputReader)
	if err != nil {
		return err
	}

	recordVal, err := atdata.UnmarshalJSON(recordBytes)
	if err != nil {
		return err
	}

	nsidStr, err := atdata.ExtractTypeJSON(recordBytes)
	if err != nil {
		return fmt.Errorf("failed to extract '$type' from record data: %w", err)
	}
	if nsidStr == "" {
		return fmt.Errorf("failed to parse '$type' from record data: empty or undefined")
	}
	nsid, err := syntax.ParseNSID(nsidStr)
	if err != nil {
		return err
	}

	rkey, err := syntax.ParseRecordKey(cmd.String("rkey"))
	if err != nil {
		return err
	}

	rcid, err := pc.PutSpaceRecord(ctx, space, nsid, rkey, recordVal)
	if err != nil {
		return err
	}

	fmt.Printf("%s\n", rcid)
	return nil
}

func runSpaceRecordDelete(ctx context.Context, cmd *cli.Command) error {
	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}
	collection, err := syntax.ParseNSID(cmd.StringArg("collection"))
	if err != nil {
		return err
	}
	rkey, err := syntax.ParseRecordKey(cmd.StringArg("rkey"))
	if err != nil {
		return err
	}

	client, err := loadAuthClient(ctx, cmd)
	if err == ErrNoAuthSession {
		return fmt.Errorf("auth required, but not logged in")
	} else if err != nil {
		return err
	}
	pc := pdsclient.PDSClient{
		APIClient:  client,
		AccountDID: *client.AccountDID,
	}

	return pc.DeleteSpaceRecord(ctx, space, collection, rkey)
}
