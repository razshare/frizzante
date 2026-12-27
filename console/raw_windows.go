//go:build windows

package console

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func Raw(in *os.File) (rst func() error, err error) {
	k32 := syscall.NewLazyDLL("kernel32.dll")
	get := k32.NewProc("GetConsoleMode")
	set := k32.NewProc("SetConsoleMode")
	const (
		EnableProcessedInput       = 0x0001
		EnableLineInput            = 0x0002
		EnableEchoInput            = 0x0004
		EnableWindowInput          = 0x0008
		EnableMouseInput           = 0x0010
		EnableInsertMode           = 0x0020
		EnableQuickEditMode        = 0x0040
		EnableExtendedFlags        = 0x0080
		EnableVirtualTerminalInput = 0x0200
	)
	hdl := in.Fd()
	var old uint32
	ret, _, eno := get.Call(
		hdl,
		uintptr(unsafe.Pointer(&old)),
	)
	if ret == 0 {
		return nil, fmt.Errorf("GetConsoleMode failed: %w", eno)
	}
	cur := old
	cur &^= EnableProcessedInput |
		EnableLineInput |
		EnableEchoInput |
		EnableWindowInput |
		EnableMouseInput |
		EnableInsertMode |
		EnableQuickEditMode
	cur |= EnableExtendedFlags |
		EnableVirtualTerminalInput
	ret, _, eno = set.Call(
		hdl,
		uintptr(cur),
	)
	if ret == 0 {
		return nil, fmt.Errorf("SetConsoleMode failed: %w", eno)
	}
	rst = func() error {
		ret, _, eno = set.Call(
			hdl,
			uintptr(old),
		)
		if ret == 0 {
			return fmt.Errorf("SetConsoleMode restore failed: %w", eno)
		}
		return nil
	}
	return
}
