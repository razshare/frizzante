package commands

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func Run(
	ctx context.Context,
	failure console.Failure,
	info console.Info,
	directory string,
	environment []string,
	program string,
	args ...string,
) (ok bool) {
	var err error
	if files.IsFile(program) {
		if program, err = filepath.Abs(program); err != nil {
			failure(err.Error())
			return
		}
	} else if program, err = exec.LookPath(program); err != nil {
		failure(err.Error())
		return
	}
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = directory
	cmd.Env = environment
	var stdout *os.File
	stdout, cmd.Stdout, _ = os.Pipe()
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			info(scanner.Text())
		}
	}()
	var stderr *os.File
	stderr, cmd.Stderr, _ = os.Pipe()
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			failure(scanner.Text())
		}
	}()
	if err = cmd.Run(); err != nil {
		failure(err.Error())
		return
	}
	ok = true
	return
}
