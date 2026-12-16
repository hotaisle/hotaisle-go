package hotaisle

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/coder/websocket"
)

const maxConsoleMessageBytes = 16 << 10

// wsConsoleConnection presents WebSocket messages as a byte stream.
type wsConsoleConnection struct {
	conn       *websocket.Conn
	ctx        context.Context
	readMu     sync.Mutex
	writeMu    sync.Mutex
	reader     io.Reader
	peerClosed bool
	closed     atomic.Bool
}

func (c *wsConsoleConnection) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	c.readMu.Lock()
	defer c.readMu.Unlock()
	for {
		if c.reader == nil {
			_, reader, err := c.conn.Reader(c.ctx)
			if err != nil {
				if websocket.CloseStatus(err) == websocket.StatusNormalClosure {
					c.peerClosed = true
					return 0, io.EOF
				}
				return 0, err
			}
			c.reader = reader
		}
		n, err := c.reader.Read(p)
		if err == io.EOF {
			c.reader = nil
			if n > 0 {
				return n, nil
			}
			continue
		}
		if err != nil {
			c.reader = nil
			if websocket.CloseStatus(err) == websocket.StatusNormalClosure {
				c.peerClosed = true
				return n, io.EOF
			}
		}
		return n, err
	}
}

func (c *wsConsoleConnection) Write(p []byte) (int, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	written := 0
	for written < len(p) {
		end := min(written+maxConsoleMessageBytes, len(p))
		if err := c.conn.Write(c.ctx, websocket.MessageBinary, p[written:end]); err != nil {
			return written, err
		}
		written = end
	}
	return written, nil
}

// Close closes the console connection
func (c *wsConsoleConnection) Close() error {
	first := !c.closed.Swap(true)
	err := c.conn.Close(websocket.StatusNormalClosure, "Connection closed by client")
	if err != nil && first && errors.Is(err, net.ErrClosed) {
		c.readMu.Lock()
		peerClosed := c.peerClosed
		c.readMu.Unlock()
		if peerClosed {
			return nil
		}
	}
	return err
}

// ConnectToConsole opens the VM console with the session's current credential.
// The context controls both the handshake and the connection lifetime.
func (s *Session) ConnectToConsole(ctx context.Context, teamHandle, vmName string) (io.ReadWriteCloser, error) {
	endpoint := virtualMachineURL(teamHandle, vmName) + "console/"
	req, err := s.c.newRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if err := s.setReqHeaders(ctx, req.Header); err != nil {
		return nil, err
	}
	s.c.applyRequestHeaders(req)
	if s.c.consoleDialer != nil {
		return s.c.consoleDialer(ctx, req)
	}
	return s.c.connectToWSConsole(req)
}

func (c *Client) connectToWSConsole(req *http.Request) (io.ReadWriteCloser, error) {
	wsURL := req.URL.Clone()
	wsURL.Scheme = "wss"
	// WebSocket performs its own upgrade status handling. Use the configured
	// transport directly, retaining the same-origin redirect restrictions.
	conn, resp, err := websocket.Dial(req.Context(), wsURL.String(), &websocket.DialOptions{
		HTTPHeader: req.Header,
		HTTPClient: &http.Client{
			Transport:     c.transport,
			Timeout:       c.client.Timeout,
			Jar:           c.client.Jar,
			CheckRedirect: c.client.CheckRedirect,
		},
	})
	if err != nil {
		if resp != nil {
			if resp.StatusCode >= http.StatusMultipleChoices {
				return nil, fmt.Errorf("connect to console: %w", checkStatus(resp))
			}
			if resp.Body != nil {
				_ = resp.Body.Close()
			}
		}
		return nil, fmt.Errorf("connect to console WebSocket: %w", err)
	}
	return &wsConsoleConnection{conn: conn, ctx: req.Context()}, nil
}

// ConnectToConsole establishes a websocket connection to a VM's console
func (t *Team) ConnectToConsole(ctx context.Context, vmName string) (io.ReadWriteCloser, error) {
	return t.s.ConnectToConsole(ctx, t.Handle, vmName)
}

// ConnectToConsole establishes a websocket connection to this VM's console
func (vm *VirtualMachine) ConnectToConsole(ctx context.Context) (io.ReadWriteCloser, error) {
	return vm.s.ConnectToConsole(ctx, vm.team, vm.Name)
}

// ConnectToConsole establishes a websocket connection to this VM's console
func (vm *VirtualMachineDetails) ConnectToConsole(ctx context.Context) (io.ReadWriteCloser, error) {
	return vm.s.ConnectToConsole(ctx, vm.team, vm.Name)
}

// ConnectToConsole establishes a websocket connection to this VM's console
func (vm *VirtualMachineState) ConnectToConsole(ctx context.Context) (io.ReadWriteCloser, error) {
	return vm.s.ConnectToConsole(ctx, vm.team, vm.vm)
}
