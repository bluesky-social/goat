package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	comatproto "github.com/bluesky-social/indigo/api/atproto"
	"github.com/bluesky-social/indigo/atproto/atclient"
	"github.com/bluesky-social/indigo/atproto/syntax"
	"github.com/stretchr/testify/assert"
)

func TestBlobDownloadClientFollowsRedirect(t *testing.T) {
	did := syntax.DID("did:plc:abc123")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/xrpc/com.atproto.sync.getBlob" {
			// the cid parameter carries the redirect target in this test
			http.Redirect(w, r, r.URL.Query().Get("cid"), http.StatusTemporaryRedirect)
			return
		}
		// object stores reject presigned requests which also carry an Authorization header
		if r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Write([]byte("blob-bytes"))
	}))
	defer srv.Close()

	// send every request to srv, whatever the host in the URL
	addr := srv.Listener.Addr().String()
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	}

	c := atclient.NewAPIClient("http://pds.example.test")
	c.Client = &http.Client{Timeout: 10 * time.Second, Transport: transport}
	c.Auth = &atclient.PasswordAuth{Session: atclient.PasswordSessionData{AccountDID: did, AccessToken: "secret"}}

	for _, target := range []string{
		"http://bucket.pds.example.test/blob?X-Amz-Signature=sig",
		"http://pds.example.test:9000/blob?X-Amz-Signature=sig",
	} {
		t.Run(target, func(t *testing.T) {
			assert := assert.New(t)

			// net/http keeps the header for these targets by default
			_, err := comatproto.SyncGetBlob(context.Background(), c, target, did.String())
			assert.Error(err)

			blob, err := comatproto.SyncGetBlob(context.Background(), blobDownloadClient(c), target, did.String())
			assert.NoError(err)
			assert.Equal([]byte("blob-bytes"), blob)
		})
	}
}
