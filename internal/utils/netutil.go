package utils

import (
	"net"
	"time"
)

func SetTCPOptions(conn net.Conn, keepAlive time.Duration, noDelay bool) {
	tc, ok := conn.(*net.TCPConn)
	if !ok {
		return
	}
	tc.SetKeepAlive(true)
	tc.SetKeepAlivePeriod(keepAlive)
	tc.SetNoDelay(noDelay)
}
