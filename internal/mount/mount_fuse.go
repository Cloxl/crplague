//go:build linux || darwin

package mount

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"

	"crplague/internal/config"
	"crplague/internal/intercept"
	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

type plagueNode struct {
	fs.LoopbackNode
	state *plagueState
}

type plagueState struct {
	filter        config.Filter
	infectShebang bool
	files         atomic.Uint64
	lines         atomic.Uint64
}

type plagueFile struct {
	fs.FileHandle
	writer      fs.FileWriter
	path        string
	state       *plagueState
	interceptor *intercept.Writer
}

func (f *plagueFile) Read(ctx context.Context, dest []byte, off int64) (fuse.ReadResult, syscall.Errno) {
	return f.FileHandle.(fs.FileReader).Read(ctx, dest, off)
}

func (f *plagueFile) Release(ctx context.Context) syscall.Errno {
	return f.FileHandle.(fs.FileReleaser).Release(ctx)
}

func (f *plagueFile) Flush(ctx context.Context) syscall.Errno {
	return f.FileHandle.(fs.FileFlusher).Flush(ctx)
}

func (f *plagueFile) Fsync(ctx context.Context, flags uint32) syscall.Errno {
	return f.FileHandle.(fs.FileFsyncer).Fsync(ctx, flags)
}

func (f *plagueFile) Getattr(ctx context.Context, out *fuse.AttrOut) syscall.Errno {
	return f.FileHandle.(fs.FileGetattrer).Getattr(ctx, out)
}

func (f *plagueFile) Setattr(ctx context.Context, in *fuse.SetAttrIn, out *fuse.AttrOut) syscall.Errno {
	return f.FileHandle.(fs.FileSetattrer).Setattr(ctx, in, out)
}

func (f *plagueFile) Write(ctx context.Context, data []byte, off int64) (uint32, syscall.Errno) {
	written, err := f.interceptor.Write(data, off)
	if err != nil {
		return 0, fs.ToErrno(err)
	}
	return written, 0
}

func newPlagueFile(fh fs.FileHandle, writer fs.FileWriter, path string, state *plagueState) *plagueFile {
	f := &plagueFile{FileHandle: fh, writer: writer, path: path, state: state}
	f.interceptor = &intercept.Writer{
		Path:          path,
		Allow:         state.filter.Allows,
		InfectShebang: state.infectShebang,
		WriteBackend: func(data []byte, off int64) (uint32, error) {
			written, errno := writer.Write(context.Background(), data, off)
			if errno != 0 {
				return 0, errno
			}
			return written, nil
		},
		OnConverted: func(lines int) {
			state.files.Add(1)
			state.lines.Add(uint64(lines))
		},
	}
	return f
}

func (n *plagueNode) Open(ctx context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno) {
	fh, fuseFlags, errno := n.LoopbackNode.Open(ctx, flags)
	if errno != 0 {
		return nil, fuseFlags, errno
	}
	w, ok := fh.(fs.FileWriter)
	if !ok {
		return fh, fuseFlags, 0
	}
	return newPlagueFile(fh, w, n.EmbeddedInode().Path(nil), n.state), fuseFlags, 0
}

func (n *plagueNode) Create(ctx context.Context, name string, flags, mode uint32, out *fuse.EntryOut) (*fs.Inode, fs.FileHandle, uint32, syscall.Errno) {
	inode, fh, fuseFlags, errno := n.LoopbackNode.Create(ctx, name, flags, mode, out)
	if errno != 0 {
		return inode, fh, fuseFlags, errno
	}
	w, ok := fh.(fs.FileWriter)
	if !ok {
		return inode, fh, fuseFlags, 0
	}
	path := filepath.Join(n.EmbeddedInode().Path(nil), name)
	return inode, newPlagueFile(fh, w, path, n.state), fuseFlags, 0
}

func Run(path string, opts Options) error {
	mountpoint, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(mountpoint)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", mountpoint)
	}
	backing := mountpoint + ".crplague-data"
	if _, err := os.Stat(backing); err == nil {
		return fmt.Errorf("backing directory already exists: %s", backing)
	}
	if err := os.Rename(mountpoint, backing); err != nil {
		return fmt.Errorf("prepare backing directory: %w", err)
	}
	if err := os.Mkdir(mountpoint, info.Mode().Perm()); err != nil {
		_ = os.Rename(backing, mountpoint)
		return err
	}
	rollback := func() { _ = os.Remove(mountpoint); _ = os.Rename(backing, mountpoint) }

	st := &plagueState{filter: config.NewFilter(opts.Extensions), infectShebang: opts.InfectShebang}
	var rootStat syscall.Stat_t
	if err := syscall.Stat(backing, &rootStat); err != nil {
		rollback()
		return err
	}
	lr := &fs.LoopbackRoot{Path: backing, Dev: uint64(rootStat.Dev)}
	lr.NewNode = func(rootData *fs.LoopbackRoot, parent *fs.Inode, name string, stat *syscall.Stat_t) fs.InodeEmbedder {
		return &plagueNode{LoopbackNode: fs.LoopbackNode{RootData: rootData}, state: st}
	}
	pr := &plagueNode{LoopbackNode: fs.LoopbackNode{RootData: lr}, state: st}
	lr.RootNode = pr
	server, err := fs.Mount(mountpoint, pr, &fs.Options{MountOptions: fuse.MountOptions{Debug: opts.Debug, Name: "crplague", FsName: backing}})
	if err != nil {
		rollback()
		return fmt.Errorf("mount: %w", err)
	}
	fmt.Printf("%s\nCRPLAGUE ACTIVE\n  mount:   %s\n  backing: %s\nOnly whitelisted text files inside this mount are affected.\nUnmount: crplague unmount %q\n%s\n", strings.Repeat("=", 64), mountpoint, backing, mountpoint, strings.Repeat("=", 64))
	server.Wait()
	fmt.Printf("已成功将 %d 次文件写入传染上 Windows 综合症（转换 %d 行）\n", st.files.Load(), st.lines.Load())
	return nil
}

func Unmount(path string) error {
	mountpoint, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	var last error
	commands := []struct {
		name string
		args []string
	}{
		{"fusermount", []string{"-u", mountpoint}},
		{"fusermount3", []string{"-u", mountpoint}},
		{"umount", []string{mountpoint}},
	}
	for _, command := range commands {
		if out, e := exec.Command(command.name, command.args...).CombinedOutput(); e == nil {
			last = nil
			break
		} else {
			last = fmt.Errorf("%s: %w: %s", command.name, e, out)
		}
	}
	if last != nil {
		return last
	}
	backing := mountpoint + ".crplague-data"
	if _, err := os.Stat(backing); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err := os.Remove(mountpoint); err != nil {
		return fmt.Errorf("remove empty mountpoint: %w", err)
	}
	if err := os.Rename(backing, mountpoint); err != nil {
		return fmt.Errorf("restore directory: %w", err)
	}
	fmt.Printf("crplague 已卸载，目录已恢复：%s\n", mountpoint)
	return nil
}
