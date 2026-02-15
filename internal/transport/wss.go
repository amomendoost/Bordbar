package transport

import (
	"crypto/tls"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WSSTransport implements Transport using WebSocket over TLS.
type WSSTransport struct {
	Paths    []string
	CertFile string
	KeyFile  string
	SNI      string
	Insecure bool
}

func (t *WSSTransport) Listen(addr string) (net.Listener, error) {
	return newWSSListener(addr, t.Paths, t.CertFile, t.KeyFile)
}

func (t *WSSTransport) Dial(addr string) (net.Conn, error) {
	path := "/"
	if len(t.Paths) > 0 {
		path = t.Paths[0]
	}
	url := "wss://" + addr + path

	tlsCfg := &tls.Config{
		InsecureSkipVerify: t.Insecure,
	}
	if t.SNI != "" {
		tlsCfg.ServerName = t.SNI
	}

	dialer := websocket.Dialer{
		TLSClientConfig: tlsCfg,
	}
	ws, _, err := dialer.Dial(url, nil)
	if err != nil {
		return nil, err
	}
	return &wssConn{ws: ws}, nil
}

type wssListener struct {
	connCh    chan net.Conn
	errCh     chan error
	ln        net.Listener
	server    *http.Server
	closeOnce sync.Once
}

func newWSSListener(addr string, paths []string, certFile, keyFile string) (*wssListener, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}

	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
	}

	ln, err := tls.Listen("tcp", addr, tlsCfg)
	if err != nil {
		return nil, err
	}

	wsl := &wssListener{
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
			wsl.connCh <- &wssConn{ws: ws}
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

func (l *wssListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.connCh:
		return conn, nil
	case err := <-l.errCh:
		return nil, err
	}
}

func (l *wssListener) Close() error {
	var err error
	l.closeOnce.Do(func() {
		err = l.server.Close()
	})
	return err
}

func (l *wssListener) Addr() net.Addr {
	return l.ln.Addr()
}

type wssConn struct {
	ws     *websocket.Conn
	reader []byte
}

func (c *wssConn) Read(b []byte) (int, error) {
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

func (c *wssConn) Write(b []byte) (int, error) {
	err := c.ws.WriteMessage(websocket.BinaryMessage, b)
	if err != nil {
		return 0, err
	}
	return len(b), nil
}

func (c *wssConn) Close() error {
	return c.ws.Close()
}

func (c *wssConn) LocalAddr() net.Addr {
	return c.ws.LocalAddr()
}

func (c *wssConn) RemoteAddr() net.Addr {
	return c.ws.RemoteAddr()
}

func (c *wssConn) SetDeadline(t time.Time) error {
	if err := c.ws.SetReadDeadline(t); err != nil {
		return err
	}
	return c.ws.SetWriteDeadline(t)
}

func (c *wssConn) SetReadDeadline(t time.Time) error {
	return c.ws.SetReadDeadline(t)
}

func (c *wssConn) SetWriteDeadline(t time.Time) error {
	return c.ws.SetWriteDeadline(t)
}
