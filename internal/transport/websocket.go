package transport

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WSTransport implements Transport using WebSocket.
type WSTransport struct {
	Paths []string
}

func (t *WSTransport) Listen(addr string) (net.Listener, error) {
	return newWSListener(addr, t.Paths, nil)
}

func (t *WSTransport) Dial(addr string) (net.Conn, error) {
	path := "/"
	if len(t.Paths) > 0 {
		path = t.Paths[0]
	}
	url := "ws://" + addr + path
	dialer := websocket.Dialer{}
	ws, _, err := dialer.Dial(url, nil)
	if err != nil {
		return nil, err
	}
	return newWSConn(ws), nil
}

// wsListener wraps an HTTP server to accept WebSocket connections as net.Listener.
type wsListener struct {
	addr    string
	connCh  chan net.Conn
	errCh   chan error
	ln      net.Listener
	server  *http.Server
	closeOnce sync.Once
}

func newWSListener(addr string, paths []string, tlsCfg interface{}) (*wsListener, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	wsl := &wsListener{
		addr:   addr,
		connCh: make(chan net.Conn, 256),
		errCh:  make(chan error, 1),
		ln:     ln,
	}

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	mux := http.NewServeMux()
	for _, p := range paths {
		p := p
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			ws, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			wsl.connCh <- newWSConn(ws)
		})
	}

	wsl.server = &http.Server{Handler: mux}
	go func() {
		if err := wsl.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			wsl.errCh <- err
		}
	}()

	return wsl, nil
}

func (l *wsListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.connCh:
		return conn, nil
	case err := <-l.errCh:
		return nil, err
	}
}

func (l *wsListener) Close() error {
	var err error
	l.closeOnce.Do(func() {
		err = l.server.Close()
	})
	return err
}

func (l *wsListener) Addr() net.Addr {
	return l.ln.Addr()
}

// wsConn wraps *websocket.Conn to implement net.Conn.
type wsConn struct {
	ws     *websocket.Conn
	reader []byte
}

func newWSConn(ws *websocket.Conn) *wsConn {
	return &wsConn{ws: ws}
}

func (c *wsConn) Read(b []byte) (int, error) {
	if len(c.reader) > 0 {
		n := copy(b, c.reader)
		c.reader = c.reader[n:]
		return n, nil
	}
	_, msg, err := c.ws.ReadMessage()
	if err != nil {
		return 0, err
	}
	n := copy(b, msg)
	if n < len(msg) {
		c.reader = msg[n:]
	}
	return n, nil
}

func (c *wsConn) Write(b []byte) (int, error) {
	err := c.ws.WriteMessage(websocket.BinaryMessage, b)
	if err != nil {
		return 0, err
	}
	return len(b), nil
}

func (c *wsConn) Close() error {
	return c.ws.Close()
}

func (c *wsConn) LocalAddr() net.Addr {
	return c.ws.LocalAddr()
}

func (c *wsConn) RemoteAddr() net.Addr {
	return c.ws.RemoteAddr()
}

func (c *wsConn) SetDeadline(t time.Time) error {
	if err := c.ws.SetReadDeadline(t); err != nil {
		return err
	}
	return c.ws.SetWriteDeadline(t)
}

func (c *wsConn) SetReadDeadline(t time.Time) error {
	return c.ws.SetReadDeadline(t)
}

func (c *wsConn) SetWriteDeadline(t time.Time) error {
	return c.ws.SetWriteDeadline(t)
}
