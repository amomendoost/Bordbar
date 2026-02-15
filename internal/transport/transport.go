package transport

import (
	"net"

	"github.com/bordbar/bordbar/internal/config"
)

// Transport abstracts the underlying network transport.
type Transport interface {
	// Listen starts a server-side listener.
	Listen(addr string) (net.Listener, error)
	// Dial connects to a remote address.
	Dial(addr string) (net.Conn, error)
}

// New creates a Transport based on config.
func New(cfg *config.Config) Transport {
	switch cfg.Transport {
	case "wsmux":
		return &WSTransport{
			Paths: cfg.Paths,
		}
	case "wssmux":
		return &WSSTransport{
			Paths:    cfg.Paths,
			CertFile: cfg.TLS.CertFile,
			KeyFile:  cfg.TLS.KeyFile,
			SNI:      cfg.TLS.SNI,
			Insecure: cfg.TLS.Insecure,
		}
	default:
		return &TCPTransport{}
	}
}
