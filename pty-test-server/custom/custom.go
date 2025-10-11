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
	// 1. create master
	mfd, err := unix.Open("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY, 0)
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

	// 4. open slave
	sfd, err := unix.Open(slaveName, unix.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		panic(err)
	}
	fmt.Println("slave fd:", sfd)

	masterFile := os.NewFile(uintptr(mfd), "master-fd")
	slaveFile := os.NewFile(uintptr(sfd), "slave-fd")

	defer masterFile.Close()
	defer slaveFile.Close()

	// 5. run bash, connect it to slave PTY
	cmd := exec.Command("/bin/bash")

	cmd.Stdin = slaveFile
	cmd.Stdout = slaveFile
	cmd.Stderr = slaveFile
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid:  true,
		Setctty: false,
		Ctty:    int(slaveFile.Fd()),
	}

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

func fork(slaveName string) error {
	var r1 uintptr
	if r1, err := forkSyscall(); err != nil {
		panic(fmt.Errorf("fork error: %d, %s", r1, err))
	}

	if r1 == 0 {
		// CHILD
		_, err := unix.Setsid() // new session
		if err != nil {
			fmt.Fprintln(os.Stderr, "setsid failed:", err)
			os.Exit(1)
		}

		// open slave inside child
		sfd, err := unix.Open(slaveName, unix.O_RDWR, 0)
		if err != nil {
			fmt.Fprintln(os.Stderr, "open slave failed:", err)
			os.Exit(1)
		}

		// set controlling terminal
		if err := setCcty(sfd); err != nil {
			panic(err)
		}

		// dup2 to stdin/out/err
		unix.Dup2(sfd, 0)
		unix.Dup2(sfd, 1)
		unix.Dup2(sfd, 2)
		if sfd > 2 {
			unix.Close(sfd)
		}

		unix.Close(mfd)

		// exec bash
		bash := "/bin/bash"
		unix.Exec(bash, []string{bash}, os.Environ())
		os.Exit(0) // unreachable
	}

	// PARENT
	childPid := int(r1)
	fmt.Println("child pid:", childPid)

	return nil
}
