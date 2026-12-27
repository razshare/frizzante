//go:build !unix && !windows

package commands

import (
	"context"

	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func Run(
	c context.Context,
	h *history.Component,
	dir string,
	env []string,
	prg string,
	args ...string,
) (ok bool) {
	h.Failure("command runner not implemented for the current platform")
	return
}
