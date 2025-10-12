package custom

import (
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"
)

func HandleConn(conn net.Conn) {
	cmd := exec.Command("/bin/bash")
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setsid = true
	cmd.SysProcAttr.Setctty = true

	// 1. create master
	mfd, err := unix.Open("/dev/ptmx", syscall.O_RDWR, 0)
	if err != nil {
		panic(err)
	}
	defer unix.Close(mfd)

	// 2. enalbe slave
	if err := unlockpt(mfd); err != nil {
		panic(err)
	}

	// 3.
	slaveName, err := ptsname(mfd)
	if err != nil {
		panic(err)
	}

	slaveFile, err := os.OpenFile(slaveName, os.O_RDWR|syscall.O_NOCTTY, 0) //nolint:gosec // Expected Open from a variable.
	if err != nil {
		panic(err)
	}

	masterFile := os.NewFile(uintptr(mfd), "master-fd")

	defer masterFile.Close()
	defer slaveFile.Close()

	// 5. run bash, connect it to slave
	cmd.Stdin = slaveFile
	cmd.Stdout = slaveFile
	cmd.Stderr = slaveFile

	if err := cmd.Start(); err != nil {
		fmt.Println("Start cmd failed")
		panic(err)
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		io.Copy(masterFile, conn)
		wg.Done()
	}()

	go func() {
		io.Copy(conn, masterFile)
		wg.Done()
	}()

	wg.Wait()
}
