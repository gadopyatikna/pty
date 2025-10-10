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

	// 2. enalbe slave
	// instead of unix.Unlockpt(master)
	var unlock int32 = 0
	if err := unix.IoctlSetInt(mfd, unix.TIOCSPTLCK, int(unlock)); err != nil {
		panic(fmt.Errorf("unlockpt: %w", err))
	}

	// 3.
	slaveName, err := ptsname(mfd)
	if err != nil {
		panic(err)
	}

	// optional. unix.Grantpt(master)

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

	defer slaveFile.Close()
	cmd.Stdin = slaveFile
	cmd.Stdout = slaveFile
	cmd.Stderr = slaveFile
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid:  true,
		Setctty: true,
		Ctty:    int(slaveFile.Fd()),
	}

	if err := cmd.Start(); err != nil {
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

func ptsname(mfd int) (string, error) {
	var n int
	if n, err := unix.IoctlGetInt(mfd, unix.TIOCGPTN); err != nil {
		panic(fmt.Errorf("TIOCGPTN: %w %d", err, n))
	}
	return fmt.Sprintf("/dev/pts/%d", n), nil

}
