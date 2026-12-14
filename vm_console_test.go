//nolint:testpackage // Exercises on-demand refresh at the console handshake.
package hotaisle

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/hotaisle/hotaisle-go/api"
)

func TestConsoleRefreshesOnDemandAndUsesOnlyBearerAccess(t *testing.T) {
	t.Parallel()
	initial, rotated := testTokenPair(), testTokenPair()
	rotated.AccessToken = api.AccessToken("ha_at_" + strings.Repeat("6", 24) + "." + strings.Repeat("7", 64))
	var refreshes, consoles atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/token/":
			refreshes.Add(1)
			if err := r.ParseForm(); err != nil || r.Form.Get("refresh_token") != initial.RefreshToken.Token() {
				t.Error("console refresh lost the current refresh credential")
			}
			_ = json.MarshalWrite(w, rotated)
		case "/api/teams/team/virtual_machines/vm/console/":
			consoles.Add(1)
			if r.Header.Get("Authorization") != "Bearer "+rotated.AccessToken.Token() ||
				r.Header.Get("X-Session-Key") != "" || r.Header.Get("X-Ssh-Public-Key") != "" {
				t.Error("console did not use exactly the current Bearer access token")
			}
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				t.Error(err)
				return
			}
			defer func() { _ = conn.CloseNow() }()
			_, _, _ = conn.Read(r.Context())
		case "/api/auth/logout/":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected console route %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := NewTLSTestClient(t, server)
	session, err := client.NewSession(initial)
	if err != nil {
		t.Fatal(err)
	}
	session.refreshAt = time.Now().Add(-time.Second)
	console, err := session.ConnectToConsole(t.Context(), "team", "vm")
	if err != nil {
		t.Fatal(err)
	}
	if err := console.Close(); err != nil {
		t.Fatal(err)
	}
	if refreshes.Load() != 1 || consoles.Load() != 1 {
		t.Fatalf("console requests: refresh=%d console=%d", refreshes.Load(), consoles.Load())
	}
	if err := session.End(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := session.ConnectToConsole(t.Context(), "team", "vm"); !errors.Is(err, ErrSessionEnded) {
		t.Fatalf("ended session opened console: %v", err)
	}
	if consoles.Load() != 1 {
		t.Fatal("ended session sent another console handshake")
	}
}

func TestConsoleWriteSplitsLargeBuffers(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	input := bytes.Repeat([]byte("console input\n"), 3500)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = conn.CloseNow() }()
		conn.SetReadLimit(16 << 10)
		got := make([]byte, 0, len(input))
		for len(got) < len(input) {
			_, data, err := conn.Read(r.Context())
			if err != nil {
				t.Error(err)
				return
			}
			got = append(got, data...)
		}
		if !bytes.Equal(got, input) {
			t.Errorf("received %d console bytes, want %d unmodified bytes", len(got), len(input))
		}
		_ = conn.Close(websocket.StatusNormalClosure, "complete")
	}))
	defer server.Close()
	client := NewTLSTestClient(t, server)
	session, err := client.NewSession(testTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	console, err := session.ConnectToConsole(ctx, "team", "vm")
	if err != nil {
		t.Fatal(err)
	}
	if n, err := console.Write(input); err != nil || n != len(input) {
		t.Fatalf("console write = %d, %v; want %d bytes", n, err, len(input))
	}
	if n, err := console.Read(make([]byte, 1)); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("console closure = %d, %v; want EOF", n, err)
	}
	if err := console.Close(); err != nil {
		t.Fatalf("close after server EOF = %v, want nil", err)
	}
	if err := console.Close(); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("second close after server EOF = %v, want net.ErrClosed", err)
	}
}

func TestConsoleReadRetainsRemainderAcrossSmallBuffers(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = conn.CloseNow() }()
		if err := conn.Write(r.Context(), websocket.MessageText, []byte("abcdef")); err != nil {
			t.Error(err)
			return
		}
		if err := conn.Write(r.Context(), websocket.MessageBinary, []byte("ghij")); err != nil {
			t.Error(err)
			return
		}
		_ = conn.Close(websocket.StatusNormalClosure, "complete")
	}))
	defer server.Close()
	client := NewTLSTestClient(t, server)
	session, err := client.NewSession(testTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	console, err := session.ConnectToConsole(ctx, "team", "vm")
	if err != nil {
		t.Fatal(err)
	}
	if n, err := console.Read(nil); n != 0 || err != nil {
		t.Fatalf("empty read = %d, %v", n, err)
	}
	got := make([]byte, 10)
	for offset := 0; offset < len(got); {
		n, err := console.Read(got[offset:min(offset+3, len(got))])
		offset += n
		if err != nil {
			t.Fatalf("small-buffer read after %d bytes: %v", offset, err)
		}
	}
	if string(got) != "abcdefghij" {
		t.Fatalf("console stream = %q", got)
	}
	if n, err := console.Read(make([]byte, 1)); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("normal console closure = %d, %v; want EOF", n, err)
	}
	if err := console.Close(); err != nil {
		t.Fatalf("close after server EOF = %v, want nil", err)
	}
	if err := console.Close(); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("second close after server EOF = %v, want net.ErrClosed", err)
	}
}
