package main

import (
	"context"
	"fmt"

	comatproto "github.com/bluesky-social/indigo/api/atproto"
	"github.com/bluesky-social/indigo/atproto/atclient"
	"github.com/bluesky-social/indigo/atproto/atcrypto"
	"github.com/bluesky-social/indigo/atproto/syntax"

	"github.com/urfave/cli/v3"
)

var cmdSpaceAccess = &cli.Command{
	Name:  "access",
	Usage: "commands for debugging space access",
	Flags: []cli.Flag{},
	Commands: []*cli.Command{
		&cli.Command{
			Name:        "credential",
			Usage:       "fetch space credential",
			Description: "The returned credential is only actually usable with a HTTP message signatures with a session key (which can be passed with --credential-pubkey).",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
			},
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:  "credential-pubkey",
					Usage: "session key as did:key (otherwise ephemeral is generated)",
				},
				&cli.StringFlag{
					Name:  "notify-svc",
					Usage: "service to register for notifications, as URL syntax",
				},
				&cli.StringFlag{
					Name:  "notify-token",
					Usage: "opaque bearer token for notifications",
				},
				&cli.BoolFlag{
					Name:  "public",
					Usage: "fetch as a public space (no delegation token) even if session available",
				},
			},
			Action: runSpaceAccessCredential,
		},
		&cli.Command{
			Name:  "delegation-token",
			Usage: "fetches a delegation token for the space",
			Arguments: []cli.Argument{
				&cli.StringArg{
					Name:     "space",
					Required: true,
				},
			},
			Action: runSpaceAccessDelegationToken,
		},
	},
}

func runSpaceAccessCredential(ctx context.Context, cmd *cli.Command) error {
	dir := configDirectory(cmd.String("plc-host"))

	space, err := syntax.ParseSpaceRef(cmd.StringArg("space"))
	if err != nil {
		return err
	}

	didkey := cmd.String("credential-pubkey")
	if didkey == "" {
		didkey, err = ephemeralPublicKey()
		if err != nil {
			return err
		}
	}

	var notify *comatproto.SpaceAuthorizeSpaceSync_Notify
	if cmd.String("notify-svc") != "" {
		notify = &comatproto.SpaceAuthorizeSpaceSync_Notify{
			Endpoint: cmd.String("notify-svc"),
			Token:    cmd.String("notify-token"),
		}
	}

	pdsClient, err := maybePDSClient(ctx, cmd)
	if err != nil {
		return err
	}

	var delegationToken *string
	if pdsClient != nil {
		tokResp, err := comatproto.SpaceGetDelegationToken(ctx, pdsClient, space.String())
		if err != nil {
			return err
		}
		delegationToken = &tokResp.Token
	}

	// configure space host client
	ident, err := dir.LookupDID(ctx, space.SpaceAuthority())
	if err != nil {
		return err
	}
	shost := ident.PDSEndpoint()
	if shost == "" {
		return fmt.Errorf("space authority has no space host endpoint registered")
	}
	shostc := atclient.NewAPIClient(shost)
	shostc.Headers.Set("User-Agent", userAgentString())

	resp, err := comatproto.SpaceAuthorizeSpaceSync(ctx, shostc, &comatproto.SpaceAuthorizeSpaceSync_Input{
		Space:           space.String(),
		DelegationToken: delegationToken,
		CredentialKey:   didkey,
		Notify:          notify,
	})
	if err != nil {
		return fmt.Errorf("failed to fetch space credential from space host: %w", err)
	}
	fmt.Println(resp.Credential)
	return nil
}

func runSpaceAccessDelegationToken(ctx context.Context, cmd *cli.Command) error {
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

	resp, err := comatproto.SpaceGetDelegationToken(ctx, client, space.String())
	if err != nil {
		return err
	}
	fmt.Println(resp.Token)
	return nil
}

func ephemeralPublicKey() (string, error) {

	sk, err := atcrypto.GeneratePrivateKeyP256()
	if err != nil {
		return "", err
	}
	pk, err := sk.PublicKey()
	if err != nil {
		return "", err
	}
	return pk.DIDKey(), nil
}
