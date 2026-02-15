package utils

import (
	"io"
	"net"
	"sync"
)

func BidirectionalCopy(a, b net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)

	copyConn := func(dst, src net.Conn) {
		defer wg.Done()
		io.Copy(dst, src)
		// Signal the other side that we're done
		if tc, ok := dst.(*net.TCPConn); ok {
			tc.CloseWrite()
		} else {
			dst.Close()
		}
	}

	go copyConn(a, b)
	go copyConn(b, a)
	wg.Wait()
}
