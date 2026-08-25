//go:build windows
// +build windows

package fsnotify

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestToWindowsWatchOps(t *testing.T) {
	tests := []struct {
		name string
		ops  Op
		want uint32
	}{
		{name: "write", ops: Write, want: sysFSMODIFY},
		{name: "attributes", ops: Chmod, want: sysFSATTRIB},
		{name: "file operations", ops: Create | Write | Remove | Rename, want: sysFSCREATE | sysFSMODIFY | sysFSDELETE | sysFSMOVE},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := toWindowsWatchOps(test.ops); got != test.want {
				t.Fatalf("toWindowsWatchOps(%v) = %#x; want %#x", test.ops, got, test.want)
			}
		})
	}
}

func TestModifiedFSnotifyFlags(t *testing.T) {
	tests := []struct {
		name      string
		requested uint64
		want      uint64
	}{
		{name: "write only", requested: sysFSMODIFY, want: sysFSMODIFY},
		{name: "attributes only", requested: sysFSATTRIB, want: sysFSATTRIB},
		{name: "legacy combined watch", requested: sysFSMODIFY | sysFSATTRIB, want: sysFSMODIFY},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := modifiedFSnotifyFlags(test.requested); got != test.want {
				t.Fatalf("modifiedFSnotifyFlags(%#x) = %#x; want %#x", test.requested, got, test.want)
			}
		})
	}
}

func TestAddWithOpsSeparatesAttributesAndWrites(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "watched.txt")
	if err := os.WriteFile(path, []byte("before"), 0600); err != nil {
		t.Fatal(err)
	}

	attributeWatcher, err := NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer attributeWatcher.Close()
	if err := attributeWatcher.AddWithOps(dir, Chmod); err != nil {
		t.Fatal(err)
	}

	writeWatcher, err := NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer writeWatcher.Close()
	if err := writeWatcher.AddWithOps(dir, Write); err != nil {
		t.Fatal(err)
	}

	attributes, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	oldAttributes, err := syscall.GetFileAttributes(attributes)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.SetFileAttributes(attributes, oldAttributes|syscall.FILE_ATTRIBUTE_HIDDEN); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = syscall.SetFileAttributes(attributes, oldAttributes)
	})

	requireEvent(t, attributeWatcher, path, Chmod)
	requireNoEvent(t, writeWatcher, path, 200*time.Millisecond)

	if err := os.WriteFile(path, []byte("after"), 0600); err != nil {
		t.Fatal(err)
	}
	requireEvent(t, writeWatcher, path, Write)
	requireNoEvent(t, attributeWatcher, path, 200*time.Millisecond)
}

func requireEvent(t *testing.T, watcher *Watcher, path string, op Op) {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for {
		select {
		case event := <-watcher.Events:
			if event.Name == path && event.Op&op != 0 {
				return
			}
		case err := <-watcher.Errors:
			t.Fatal(err)
		case <-timer.C:
			t.Fatalf("timed out waiting for %s event for %s", op, path)
		}
	}
}

func requireNoEvent(t *testing.T, watcher *Watcher, path string, timeout time.Duration) {
	t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case event := <-watcher.Events:
			if event.Name == path {
				t.Fatalf("unexpected event for %s: %s", path, event.Op)
			}
		case err := <-watcher.Errors:
			t.Fatal(err)
		case <-timer.C:
			return
		}
	}
}
