package creak

import (
	"fmt"
	"io"
	"net"
	"os/exec"
	"sync"

	"github.com/creack/pty"
)

func HandleConn(conn net.Conn) {
	defer conn.Close()

	cmd := exec.Command("/bin/bash")
	f, err := pty.Start(cmd)

	if err != nil {
		fmt.Println("pty start:", err)
		return
	}
	defer f.Close()

	wg := sync.WaitGroup{}
	wg.Add(2)

	go func() {
		io.Copy(f, conn) // network → PTY
		wg.Done()
	}()

	go func() {
		io.Copy(conn, f) // PTY → network
		wg.Done()
	}()

	wg.Wait()
}
