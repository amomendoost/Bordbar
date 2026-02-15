package transport

import "net"

// TCPTransport implements Transport using plain TCP.
type TCPTransport struct{}

func (t *TCPTransport) Listen(addr string) (net.Listener, error) {
	return net.Listen("tcp", addr)
}

func (t *TCPTransport) Dial(addr string) (net.Conn, error) {
	return net.Dial("tcp", addr)
}
