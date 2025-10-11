package custom

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/unix"
)

func setCcty(fd int) error {
	if err := unix.IoctlSetInt(fd, unix.TIOCSCTTY, 0); err != nil {
		panic(fmt.Errorf("setCcty error: %w", err))
	}
	return nil
}

func unlockpt(fd int) error {
	var unlock int32 = 0
	if err := unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, int(unlock)); err != nil {
		panic(fmt.Errorf("unlockpt error: %w", err))
	}
	return nil
}

func ptsname(fd int) (string, error) {
	var n int
	if n, err := unix.IoctlGetInt(fd, unix.TIOCGPTN); err != nil {
		panic(fmt.Errorf("ptsname error: %w %d", err, n))
	}
	return fmt.Sprintf("/dev/pts/%d", n), nil
}

func forkSyscall() (uintptr, error) {
	r1, _, errno := unix.RawSyscall(unix.SYS_FORK, 0, 0, 0)
	if errno != 0 {
		return 0, errno
	}
	return r1, nil
}

func unlockptSyscall(fd int) error {
	var u int32
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(unix.TIOCSPTLCK), uintptr(unsafe.Pointer(&u)))
	if errno != 0 {
		return errno
	}
	return nil
}

func ptsnameSyscall(fd int) (string, error) {
	var n uint32
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(unix.TIOCGPTN), uintptr(unsafe.Pointer(&n)))
	if errno != 0 {
		return "", errno
	}
	return fmt.Sprintf("/dev/pts/%d", n), nil
}
