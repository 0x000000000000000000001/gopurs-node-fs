package sync

// Uses gopurs_runtime for polymorphic Buffer/String payloads, options records, and Nullable file positions/modes.
import (
	"fmt"
	"gopurs/output/gopurs_runtime"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func syncExtractOptions(opts any) map[string]gopurs_runtime.Value {
	if v, ok := opts.(gopurs_runtime.Value); ok {
		return gopurs_runtime.RecordToMap(v)
	}
	return nil
}

func syncHasEncoding(opts any) bool {
	if m := syncExtractOptions(opts); m != nil {
		_, ok := m["encoding"]
		return ok
	}
	if m, ok := opts.(map[string]any); ok {
		_, ok2 := m["encoding"]
		return ok2
	}
	return false
}

func syncExtractWriteBytes(content any) []byte {
	switch v := content.(type) {
	case string:
		return []byte(v)
	case []byte:
		return v
	case gopurs_runtime.Value:
		if v.Type == gopurs_runtime.TypeString {
			return []byte(v.StrVal())
		}
		if v.Type == gopurs_runtime.TypeAny && v.UnsafePtr != nil {
			if b, ok := (*(*any)(v.UnsafePtr)).([]byte); ok {
				return b
			}
			if s, ok := (*(*any)(v.UnsafePtr)).(string); ok {
				return []byte(s)
			}
		}
	}
	return []byte{}
}

func syncNullableInt64(v any) (int64, bool) {
	if v == nil {
		return 0, false
	}
	if val, ok := v.(gopurs_runtime.Value); ok {
		switch val.Type {
		case gopurs_runtime.TypeInt:
			return val.IntVal, true
		case gopurs_runtime.TypeFloat:
			return int64(val.FloatVal()), true
		case gopurs_runtime.TypeAny:
			if val.UnsafePtr == nil {
				return 0, false
			}
			inner := *(*any)(val.UnsafePtr)
			if inner == nil {
				return 0, false
			}
			return syncNullableInt64(inner)
		default:
			return 0, false
		}
	}
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case float64:
		return int64(n), true
	default:
		return 0, false
	}
}

func syncParseFileFlags(flags string) int {
	switch flags {
	case "r":
		return syscall.O_RDONLY
	case "r+":
		return syscall.O_RDWR
	case "rs":
		return syscall.O_RDONLY | syscall.O_SYNC
	case "rs+":
		return syscall.O_RDWR | syscall.O_SYNC
	case "w":
		return syscall.O_WRONLY | syscall.O_CREAT | syscall.O_TRUNC
	case "wx":
		return syscall.O_WRONLY | syscall.O_CREAT | syscall.O_EXCL
	case "w+":
		return syscall.O_RDWR | syscall.O_CREAT | syscall.O_TRUNC
	case "wx+":
		return syscall.O_RDWR | syscall.O_CREAT | syscall.O_EXCL
	case "a":
		return syscall.O_WRONLY | syscall.O_CREAT | syscall.O_APPEND
	case "ax":
		return syscall.O_WRONLY | syscall.O_CREAT | syscall.O_APPEND | syscall.O_EXCL
	case "a+":
		return syscall.O_RDWR | syscall.O_CREAT | syscall.O_APPEND
	case "ax+":
		return syscall.O_RDWR | syscall.O_CREAT | syscall.O_APPEND | syscall.O_EXCL
	default:
		return syscall.O_RDWR | syscall.O_CREAT
	}
}

func syncSliceWindow(buf []byte, offset int64, length int64) []byte {
	off := int(offset)
	if off < 0 {
		off = 0
	}
	if off > len(buf) {
		off = len(buf)
	}
	end := off + int(length)
	if end < off {
		end = off
	}
	if end > len(buf) {
		end = len(buf)
	}
	return buf[off:end]
}

func ReadFileSyncImpl(path string, opts any) any {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	if syncHasEncoding(opts) {
		return string(data)
	}
	return gopurs_runtime.Any(data)
}

func WriteFileSyncImpl(path string, content any, _ any) {
	if err := os.WriteFile(path, syncExtractWriteBytes(content), 0644); err != nil {
		panic(err)
	}
}

func AccessImpl(path string, mode int64) {
	info, err := os.Stat(path)
	if err != nil {
		panic(err)
	}
	perm := info.Mode().Perm()
	if mode&4 != 0 && perm&0444 == 0 {
		panic(os.ErrPermission)
	}
	if mode&2 != 0 && perm&0222 == 0 {
		panic(os.ErrPermission)
	}
	if mode&1 != 0 && perm&0111 == 0 {
		panic(os.ErrPermission)
	}
}

func CopyFileImpl(src string, dest string, mode int64) {
	if mode&1 != 0 { // COPYFILE_EXCL
		if _, err := os.Stat(dest); err == nil {
			panic(os.ErrExist)
		}
	}
	data, err := os.ReadFile(src)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(dest, data, 0644); err != nil {
		panic(err)
	}
}

func MkdtempImpl(prefix string, _ string) string {
	var dir, pat string
	if strings.HasSuffix(prefix, string(os.PathSeparator)) {
		dir = prefix
		pat = "*"
	} else {
		dir = filepath.Dir(prefix)
		pat = filepath.Base(prefix) + "*"
	}
	name, err := os.MkdirTemp(dir, pat)
	if err != nil {
		panic(err)
	}
	return name
}

func RenameSyncImpl(oldpath string, newpath string) {
	if err := os.Rename(oldpath, newpath); err != nil {
		panic(err)
	}
}

func TruncateSyncImpl(path string, length int64) {
	if err := os.Truncate(path, length); err != nil {
		panic(err)
	}
}

func ChownSyncImpl(path string, uid int64, gid int64) {
	if err := os.Chown(path, int(uid), int(gid)); err != nil {
		panic(err)
	}
}

func ChmodSyncImpl(path string, mode string) {
	permissions, err := strconv.ParseUint(mode, 8, 32)
	if err != nil {
		panic(err)
	}
	if err := os.Chmod(path, os.FileMode(permissions)); err != nil {
		panic(err)
	}
}

func StatSyncImpl(path string) os.FileInfo {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			panic(fmt.Errorf("ENOENT: %w", err))
		}
		panic(err)
	}
	return info
}

func LstatSyncImpl(path string) os.FileInfo {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			panic(fmt.Errorf("ENOENT: %w", err))
		}
		panic(err)
	}
	return info
}

func LinkSyncImpl(oldpath string, newpath string) {
	if err := os.Link(oldpath, newpath); err != nil {
		panic(err)
	}
}

func SymlinkSyncImpl(target string, linkpath string, _ string) {
	if err := os.Symlink(target, linkpath); err != nil {
		panic(err)
	}
}

func ReadlinkSyncImpl(path string) string {
	link, err := os.Readlink(path)
	if err != nil {
		panic(err)
	}
	return link
}

func RealpathSyncImpl(path string, _ any) string {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		panic(err)
	}
	abs, err := filepath.Abs(resolved)
	if err != nil {
		panic(err)
	}
	return abs
}

func UnlinkSyncImpl(path string) {
	if err := os.Remove(path); err != nil {
		panic(err)
	}
}

func RmdirSyncImpl(path string, _ any) {
	if err := os.Remove(path); err != nil {
		panic(err)
	}
}

func RmSyncImpl(path string, opts any) {
	recursive := false
	force := false
	if m := syncExtractOptions(opts); m != nil {
		if v, ok := m["recursive"]; ok {
			recursive = v.IntVal != 0
		}
		if v, ok := m["force"]; ok {
			force = v.IntVal != 0
		}
	}
	if recursive {
		if !force {
			if _, err := os.Lstat(path); err != nil {
				panic(err)
			}
		}
		if err := os.RemoveAll(path); err != nil {
			panic(err)
		}
		return
	}
	if err := os.Remove(path); err != nil {
		if force && os.IsNotExist(err) {
			return
		}
		panic(err)
	}
}

func MkdirSyncImpl(path string, opts any) {
	recursive := false
	perm := os.FileMode(0777)
	if m := syncExtractOptions(opts); m != nil {
		if v, ok := m["recursive"]; ok {
			recursive = v.IntVal != 0
		}
		if v, ok := m["mode"]; ok && v.Type == gopurs_runtime.TypeString {
			if parsed, err := strconv.ParseUint(v.StrVal(), 8, 32); err == nil {
				perm = os.FileMode(parsed)
			}
		}
	}
	var err error
	if recursive {
		err = os.MkdirAll(path, perm)
	} else {
		err = os.Mkdir(path, perm)
	}
	if err != nil {
		panic(err)
	}
}

func ReaddirSyncImpl(path string) []string {
	entries, err := os.ReadDir(path)
	if err != nil {
		panic(err)
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func UtimesSyncImpl(path string, atime int64, mtime int64) {
	if err := os.Chtimes(path, time.Unix(atime, 0), time.Unix(mtime, 0)); err != nil {
		panic(err)
	}
}

func AppendFileSyncImpl(path string, content any, _ any) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if _, err := f.Write(syncExtractWriteBytes(content)); err != nil {
		panic(err)
	}
}

func OpenSyncImpl(path string, flags string, mode any) int64 {
	perm := uint32(0666)
	if m, ok := syncNullableInt64(mode); ok {
		perm = uint32(m)
	}
	fd, err := syscall.Open(path, syncParseFileFlags(flags), perm)
	if err != nil {
		panic(&os.PathError{Op: "open", Path: path, Err: err})
	}
	return int64(fd)
}

func ReadSyncImpl(fd int64, buffer []byte, offset int64, length int64, position any) int64 {
	dst := syncSliceWindow(buffer, offset, length)
	var (
		n   int
		err error
	)
	if pos, ok := syncNullableInt64(position); ok {
		n, err = syscall.Pread(int(fd), dst, pos)
	} else {
		n, err = syscall.Read(int(fd), dst)
	}
	if err != nil {
		panic(err)
	}
	return int64(n)
}

func WriteSyncImpl(fd int64, buffer []byte, offset int64, length int64, position any) int64 {
	src := syncSliceWindow(buffer, offset, length)
	var (
		n   int
		err error
	)
	if pos, ok := syncNullableInt64(position); ok {
		n, err = syscall.Pwrite(int(fd), src, pos)
	} else {
		n, err = syscall.Write(int(fd), src)
	}
	if err != nil {
		panic(err)
	}
	return int64(n)
}

func CloseSyncImpl(fd int64) {
	if err := syscall.Close(int(fd)); err != nil {
		panic(err)
	}
}

func ExistsSyncImpl(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func FsyncSyncImpl(fd int64) {
	if err := syscall.Fsync(int(fd)); err != nil {
		panic(err)
	}
}
