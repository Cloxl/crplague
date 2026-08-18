//go:build !linux && !darwin

package mount

import (
	"fmt"
	"runtime"
)

func Run(path string, opts Options) error {
	return fmt.Errorf("FUSE mounting is supported on Linux and macOS; current OS is %s", runtime.GOOS)
}

func Unmount(path string) error {
	return fmt.Errorf("FUSE unmounting is supported on Linux and macOS; current OS is %s", runtime.GOOS)
}
