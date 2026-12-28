//go:build unix

package console

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func Raw(in *os.File) (rst func() error, err error) {
	fd := int(in.Fd())
	var old syscall.Termios
	var eno syscall.Errno
	if _, _, eno = syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCGETS),
		uintptr(unsafe.Pointer(&old)),
	); eno != 0 {
		err = fmt.Errorf("syscall to ioctl (TCGETS) failed on %q (fd %d): %w", in.Name(), fd, eno)
		return
	}
	cur := old
	cur.Iflag &^= syscall.IXON |
		syscall.IXOFF |
		syscall.ICRNL |
		syscall.INLCR |
		syscall.IGNCR |
		syscall.BRKINT |
		syscall.PARMRK |
		syscall.ISTRIP |
		syscall.INPCK
	cur.Oflag &^= syscall.OPOST
	cur.Lflag &^= syscall.ICANON |
		syscall.ECHO |
		syscall.ECHOE |
		syscall.ECHOK |
		syscall.ECHONL |
		syscall.ISIG |
		syscall.IEXTEN
	cur.Cflag &^= syscall.CSIZE | syscall.PARENB
	cur.Cflag |= syscall.CS8
	cur.Cc[syscall.VMIN] = 1
	cur.Cc[syscall.VTIME] = 0
	if _, _, eno = syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&cur)),
	); eno != 0 {
		err = fmt.Errorf("syscall to ioctl (TCSETS) failed on %q (fd %d): %w", in.Name(), fd, eno)
		return
	}
	rst = func() (err error) {
		if _, _, eno = syscall.Syscall(
			syscall.SYS_IOCTL,
			uintptr(fd),
			uintptr(syscall.TCSETS),
			uintptr(unsafe.Pointer(&old)),
		); eno != 0 {
			err = errors.Join(err, eno)
		}
		return
	}
	return
}
