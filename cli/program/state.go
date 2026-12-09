package program

import (
	"sync"

	"github.com/razshare/frizzante/v2/internal/project/lib/tui/events"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/history"
)

var State struct {
	History         []history.Item
	Mutex           sync.Mutex
	QueuedEvent     *events.Event
	PendingMessages map[string]string
	CreateProject   struct {
		Active      bool
		ProjectName string
		Handler     func()
	}
	Dev struct {
		Active bool
	}
	Configure struct {
		Active bool
	}
	Install struct {
		Active bool
	}
	Update struct {
		Active bool
	}
	Migrate struct {
		Active bool
	}
	Build struct {
		Active bool
	}
	PreBuild struct {
		Active bool
	}
	PostBuild struct {
		Active bool
	}
	Package struct {
		Active bool
	}
	PackageWatch struct {
		Active bool
	}
	Generate struct {
		Active bool
	}
	AssemblyExplorer struct {
		Active bool
	}
	Check struct {
		Active bool
	}
	Format struct {
		Active bool
	}
	Clean struct {
		Active bool
	}
	Reset struct {
		Active bool
	}
	LockPackages struct {
		Active bool
	}
	Test struct {
		Active bool
	}
	Version struct {
		Active bool
	}
}
