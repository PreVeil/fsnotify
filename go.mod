module github.com/fsnotify/fsnotify

go 1.16

require (
	github.com/rakyll/gotest v0.0.6 // indirect
	golang.org/x/sys v0.0.0-20220825204002-c680a09ffe64
)

retract (
	v1.5.3 // Published an incorrect branch accidentally https://github.com/fsnotify/fsnotify/issues/445
	v1.5.0 // Contains symlink regression https://github.com/fsnotify/fsnotify/pull/394
)
