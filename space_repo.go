package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	comatproto "github.com/bluesky-social/indigo/api/atproto"
	"github.com/bluesky-social/indigo/atproto/syntax"
	"tangled.org/bnewbold.net/cobalt/atspace"

	"github.com/urfave/cli/v3"
)

var cmdSpaceRepo = &cli.Command{
	Name:  "repo",
	Usage: "commands for space repos",
	Flags: []cli.Flag{},
	Commands: []*cli.Command{
		&cli.Command{
			Name:    "list",
			Aliases: []string{"ls"},
			Usage:   "list all space repos for the current account",
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:  "json",
					Usage: "output as JSON lines (not table)",
				},
			},
			Action: runSpaceRepoList,
		},
		&cli.Command{
			Name:  "export",
			Usage: "download space repo STAR file",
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
					Name:    "output",
					Aliases: []string{"o"},
					Usage:   "file path for STAR download",
				},
				&cli.BoolFlag{
					Name:  "public",
					Usage: "fetch as a public space (no delegation token) even if session available",
				},
			},
			Action: runSpaceRepoExport,
		},
		&cli.Command{
			Name:  "import",
			Usage: "upload space repo STAR file (eg, for migration)",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "path",
					Required: true,
				},
			},
			Action: runSpaceRepoImport,
		},
		&cli.Command{
			Name:  "clear",
			Usage: "delete all records from a space repo for current account",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
			},
			Action: runSpaceRepoClear,
		},
		&cli.Command{
			Name:  "latest",
			Usage: "print commit metadata for space repo",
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
			Action: runSpaceRepoLatest,
		},
		&cli.Command{
			Name:  "oplog",
			Usage: "print space repo operations (ops)",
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
					Name:  "since",
					Usage: "revision (TID) to show ops since",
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
			Action: runSpaceRepoOplog,
		},
		&cli.Command{
			Name:  "verify",
			Usage: "check integrity (but not authenticity) of space repo STAR file",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "star-file",
					Required: true,
				},
			},
			Flags:  []cli.Flag{},
			Action: runSpaceRepoVerify,
		},
	},
}

func runSpaceRepoList(ctx context.Context, cmd *cli.Command) error {

	client, err := loadAuthClient(ctx, cmd)
	if err == ErrNoAuthSession {
		return fmt.Errorf("PDS auth required, but not logged in")
	} else if err != nil {
		return err
	}

	cursor := ""
	for {
		// ctx, c, cursor string, limit int64, spaceDid string, spaceType string
		resp, err := comatproto.SpaceListSpaces(ctx, client, cursor, int64(100), "", "")
		if err != nil {
			return err
		}
		for _, entry := range resp.Spaces {
			if cmd.Bool("json") {
				if err := printLineJSON(entry); err != nil {
					return err
				}
			} else {
				if entry.RepoRev != nil {
					fmt.Printf("%s\t%s\n", entry.Space, *entry.RepoRev)
				} else {
					fmt.Printf("%s\t-\n", entry.Space)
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

func runSpaceRepoExport(ctx context.Context, cmd *cli.Command) error {
	dir := configDirectory(cmd.String("plc-host"))

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}
	username := cmd.StringArg("repo")
	if username == "" {
		return fmt.Errorf("need to provide username as an argument")
	}
	ident, err := resolveIdent(ctx, cmd, username)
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

	starPath := cmd.String("output")
	if starPath == "" {
		// NOTE: having the rev in the the path might be nice
		now := time.Now().Format("20060102150405")
		// XXX: somehow encode the space-ref in the filename?
		starPath = fmt.Sprintf("%s.%s.space.star", username, now)
	}
	output, err := getFileOrStdout(starPath)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("file already exists: %s", starPath)
		}
		return err
	}
	defer output.Close()
	if starPath != stdIOPath {
		fmt.Printf("downloading to: %s\n", starPath)
	}
	body, err := sc.GetSpaceRepoBytes(ctx, ident.DID)
	if err != nil {
		// TODO: clean up file if error?
		return err
	}
	_, err = io.Copy(output, bytes.NewBuffer(body))
	// TODO: clean up file if error?
	return err
}

func runSpaceRepoImport(ctx context.Context, cmd *cli.Command) error {

	starPath := cmd.StringArg("path")

	client, err := loadAuthClient(ctx, cmd)
	if err == ErrNoAuthSession {
		return fmt.Errorf("auth required, but not logged in")
	} else if err != nil {
		return err
	}

	// longer timeout for big uploads
	client.Client.Timeout = 300 * time.Second

	// TODO: could stream instead of reading full file
	fileBytes, err := os.ReadFile(starPath)
	if err != nil {
		return err
	}

	err = comatproto.SpaceImportRepo(ctx, client, bytes.NewReader(fileBytes))
	if err != nil {
		return fmt.Errorf("failed to import repo: %w", err)
	}

	return nil
}

func runSpaceRepoClear(ctx context.Context, cmd *cli.Command) error {

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}

	client, err := loadAuthClient(ctx, cmd)
	if err == ErrNoAuthSession {
		return fmt.Errorf("auth required, but not logged in")
	} else if err != nil {
		return err
	}

	_, err = comatproto.SpaceClearRecords(ctx, client, &comatproto.SpaceClearRecords_Input{
		Space: space.String(),
		Repo:  client.AccountDID.String(),
	})
	if err != nil {
		return fmt.Errorf("failed to clear repo records: %w", err)
	}

	return nil
}

func runSpaceRepoLatest(ctx context.Context, cmd *cli.Command) error {
	dir := configDirectory(cmd.String("plc-host"))

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}
	username := cmd.StringArg("repo")
	if username == "" {
		return fmt.Errorf("need to provide username as an argument")
	}
	ident, err := resolveIdent(ctx, cmd, username)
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

	commit, err := sc.GetLatestSpaceCommit(ctx, ident.DID)
	if err != nil {
		return err
	}

	// TODO: handle byte encoding as atdata correctly?
	return printPrettyJSON(commit)
}

func runSpaceRepoOplog(ctx context.Context, cmd *cli.Command) error {
	dir := configDirectory(cmd.String("plc-host"))

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}
	username := cmd.StringArg("repo")
	if username == "" {
		return fmt.Errorf("need to provide username as an argument")
	}
	ident, err := resolveIdent(ctx, cmd, username)
	if err != nil {
		return err
	}

	var since syntax.TID
	rawsince := cmd.String("since")
	if rawsince != "" {
		since, err = syntax.ParseTID(rawsince)
		if err != nil {
			return fmt.Errorf("invalid 'since' revision: %w", err)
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

	cursor := ""
	for {
		_, entries, next, err := sc.ListSpaceRepoOps(ctx, ident.DID, since, cursor)
		if err != nil {
			return err
		}

		for _, op := range entries {

			c := "nil"
			if op.CID != nil {
				c = op.CID.String()
			}
			prev := "nil"
			if op.Prev != nil {
				prev = op.Prev.String()
			}
			if cmd.Bool("json") {
				if err := printLineJSON(op); err != nil {
					return err
				}
			} else {
				fmt.Printf("%s\t%s/%s\t%v\t%v\n", op.Revision, op.Collection, op.RecordKey, prev, c)
			}
		}
		if next == "" {
			break
		}
		cursor = next
	}

	return nil
}

func runSpaceRepoVerify(ctx context.Context, cmd *cli.Command) error {
	starPath := cmd.StringArg("star-file")
	fi, err := os.Open(starPath)
	if err != nil {
		return fmt.Errorf("failed to open STAR file: %w", err)
	}
	defer fi.Close()

	if err := atspace.VerifyRepo(atspace.NewRepoReader(fi)); err != nil {
		return err
	}

	fmt.Println("valid")
	return nil
}
