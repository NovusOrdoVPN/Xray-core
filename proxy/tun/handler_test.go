package tun

import (
	"context"
	"testing"

	"github.com/xtls/xray-core/common/net"
)

// resetConn stands for a gVisor TCP connection that the peer reset between
// the end of the handshake and the handler: gonet's RemoteAddr() answers nil
// for an endpoint that is no longer connected.
type resetConn struct {
	net.Conn
	closed bool
}

func (c *resetConn) RemoteAddr() net.Addr { return nil }

func (c *resetConn) Close() error {
	c.closed = true
	return nil
}

// A connection without a remote address must be dropped, not panic: the
// panic ("Net: Unknown address type.") is on a goroutine nothing recovers
// and takes the whole process down.
func TestHandleConnectionResetBeforeHandling(t *testing.T) {
	handler := &Handler{ctx: context.Background(), config: &Config{}}
	conn := &resetConn{}

	handler.HandleConnection(conn, net.TCPDestination(net.LocalHostIP, net.Port(8080)))

	if !conn.closed {
		t.Fatal("the connection was not closed")
	}
}
