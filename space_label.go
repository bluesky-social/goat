package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/bluesky-social/indigo/api/agnostic"
	comatproto "github.com/bluesky-social/indigo/api/atproto"
	"github.com/bluesky-social/indigo/atproto/syntax"
	"tangled.org/bnewbold.net/cobalt/pdsclient"

	"github.com/urfave/cli/v3"
)

var cmdSpaceLabel = &cli.Command{
	Name:  "label",
	Usage: "commands for space label records",
	Flags: []cli.Flag{},
	Commands: []*cli.Command{
		&cli.Command{
			Name:        "create",
			Usage:       "new space label record",
			Description: "This command is naive: it does not check for any existing label records with the same subject and value.",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
				&cli.StringArg{
					Name:     "subject",
					Required: true,
				},
				&cli.StringArg{
					Name:     "value",
					Required: true,
				},
			},
			Action: runSpaceLabelCreate,
		},
		&cli.Command{
			Name:        "delete",
			Usage:       "removes label record matching subject and value",
			Description: "This command is naive: it only removes the first matching label record.",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
				&cli.StringArg{
					Name:     "subject",
					Required: true,
				},
				&cli.StringArg{
					Name:     "value",
					Required: true,
				},
			},
			Action: runSpaceLabelDelete,
		},
	},
}

func runSpaceLabelCreate(ctx context.Context, cmd *cli.Command) error {
	// TODO: cid, exp
	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}
	subject, err := syntax.ParseURI(cmd.StringArg("subject"))
	if err != nil {
		return err
	}
	val := cmd.StringArg("value")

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

	nsid := syntax.NSID("com.atproto.label.record")
	record := comatproto.LabelRecord{
		LexiconTypeID: nsid.String(),
		Uri:           subject.String(),
		Val:           val,
		Cts:           syntax.DatetimeNow().String(),
	}

	rkey := syntax.RecordKey("")
	ruri, rcid, err := pc.CreateSpaceRecord(ctx, space, nsid, rkey, &record)
	if err != nil {
		return err
	}

	fmt.Printf("%s\t%s\n", ruri, rcid)
	return nil
}

func runSpaceLabelDelete(ctx context.Context, cmd *cli.Command) error {
	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}
	subject, err := syntax.ParseURI(cmd.StringArg("subject"))
	if err != nil {
		return err
	}
	val := cmd.StringArg("value")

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

	collection := "com.atproto.label.record"
	excludeValues := false
	limit := int64(100)
	cursor := ""
	for {
		// ctx, client, collection string, cursor string, excludeValues bool, limit int64, repo string, space string
		resp, err := agnostic.SpaceListRecords(ctx, pc, collection, cursor, excludeValues, limit, pc.AccountDID.String(), space.String())
		if err != nil {
			return err
		}
		for _, entry := range resp.Records {
			if entry.Value == nil {
				slog.Warn("missing label record")
				continue
			}

			var lbl *comatproto.LabelRecord
			err := json.Unmarshal(*entry.Value, &lbl)
			if err != nil {
				slog.Warn("malformed label record", "err", err)
				continue
			}
			if lbl.Uri == subject.String() && lbl.Val == val {
				if err := pc.DeleteSpaceRecord(ctx, space, syntax.NSID(entry.Collection), syntax.RecordKey(entry.Rkey)); err != nil {
					return err
				}
				fmt.Println("deleted")
				return nil
			}
		}
		if resp.Cursor != nil && *resp.Cursor != "" {
			cursor = *resp.Cursor
		} else {
			break
		}
	}

	return fmt.Errorf("label not found")
}
