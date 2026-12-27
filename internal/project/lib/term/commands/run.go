package commands

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
	"github.com/razshare/frizzante/v2/platforms"
)

func Run(
	c context.Context,
	h *history.Component,
	dir string,
	env []string,
	prg string,
	args ...string,
) (ok bool) {
	var err error
	if files.IsFile(prg) {
		if prg, err = filepath.Abs(prg); err != nil {
			h.Failure(err.Error())
			return
		}
	} else if prg, err = exec.LookPath(prg); err != nil {
		h.Failure(err.Error())
		return
	}
	cmd := exec.Command(prg, args...)
	cmd.Stdin = os.Stdin
	cmd.Dir = dir
	cmd.Env = env
	var stdout *os.File
	stdout, cmd.Stdout, _ = os.Pipe()
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			h.Info(scanner.Text())
		}
	}()
	var stderr *os.File
	stderr, cmd.Stderr, _ = os.Pipe()
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			h.Warning(scanner.Text())
		}
	}()
	go func() {
		<-c.Done()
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
		h.Failure(err.Error())
		return
	}
	_ = cmd.Wait()
	ok = true
	return
}
