package main

var State struct {
	CreateProject struct {
		Active  bool
		Handler func()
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
