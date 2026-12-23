package commands

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/razshare/frizzante/v2/cli/tui/history"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
	"github.com/razshare/frizzante/v2/platforms"
)

func Run(
	ctx context.Context,
	hst *history.Component,
	directory string,
	environment []string,
	program string,
	args ...string,
) (ok bool) {
	var err error
	if files.IsFile(program) {
		if program, err = filepath.Abs(program); err != nil {
			hst.Failure(err.Error())
			return
		}
	} else if program, err = exec.LookPath(program); err != nil {
		hst.Failure(err.Error())
		return
	}
	cmd := exec.Command(program, args...)
	cmd.Stdin = os.Stdin
	cmd.Dir = directory
	cmd.Env = environment
	var stdout *os.File
	stdout, cmd.Stdout, _ = os.Pipe()
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			hst.Info(scanner.Text())
		}
	}()
	var stderr *os.File
	stderr, cmd.Stderr, _ = os.Pipe()
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			hst.Warning(scanner.Text())
		}
	}()
	go func() {
		<-ctx.Done()
		switch platforms.Detect() {
		case platforms.WindowsAmd64,
			platforms.WindowsArm64:
			_ = cmd.Process.Kill()
		default:
			_ = cmd.Process.Signal(syscall.SIGTERM)
		}
	}()
	Group.Add(1)
	defer Group.Done()
	if err = cmd.Run(); err != nil {
		hst.Failure(err.Error())
		return
	}
	_ = cmd.Wait()
	ok = true
	return
}
