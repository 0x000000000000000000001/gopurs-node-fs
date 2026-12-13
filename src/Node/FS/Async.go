package async

// Uses gopurs_runtime for event loop retention, options records, Buffer/String payloads, and Nullable/boxed callback arguments.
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

func asyncRun(fn func()) {
	gopurs_runtime.Retain()
	go func() {
		defer gopurs_runtime.Release()
		fn()
	}()
}

func asyncExtractOptions(opts any) map[string]gopurs_runtime.Value {
	if v, ok := opts.(gopurs_runtime.Value); ok {
		return gopurs_runtime.RecordToMap(v)
	}
	return nil
}

func asyncHasEncoding(opts any) bool {
	if m := asyncExtractOptions(opts); m != nil {
		_, ok := m["encoding"]
		return ok
	}
	if m, ok := opts.(map[string]any); ok {
		_, ok2 := m["encoding"]
		return ok2
	}
	return false
}

func asyncExtractWriteBytes(content any) []byte {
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

func asyncNullableInt64(v any) (int64, bool) {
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
			return asyncNullableInt64(inner)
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

func asyncParseFileFlags(flags string) int {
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

func asyncSliceWindow(buf []byte, offset int64, length int64) []byte {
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

func MkdirImpl(path string, opts any, cb func(any, any) any) {
	asyncRun(func() {
		recursive := false
		perm := os.FileMode(0777)
		if m := asyncExtractOptions(opts); m != nil {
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
		cb(err, nil)
	})
}

func ReadFileImpl(path string, opts any, cb func(any, any) any) {
	asyncRun(func() {
		data, err := os.ReadFile(path)
		if err != nil {
			cb(err, nil)
			return
		}
		if asyncHasEncoding(opts) {
			cb(nil, string(data))
		} else {
			cb(nil, gopurs_runtime.Any(data))
		}
	})
}

func WriteFileImpl(path string, content any, _ any, cb func(any, any) any) {
	asyncRun(func() {
		err := os.WriteFile(path, asyncExtractWriteBytes(content), 0644)
		cb(err, nil)
	})
}

func AccessImpl(path string, mode int64, cb func(any) any) {
	asyncRun(func() {
		info, err := os.Stat(path)
		if err != nil {
			cb(err)
			return
		}
		perm := info.Mode().Perm()
		if mode&4 != 0 && perm&0444 == 0 {
			cb(os.ErrPermission)
			return
		}
		if mode&2 != 0 && perm&0222 == 0 {
			cb(os.ErrPermission)
			return
		}
		if mode&1 != 0 && perm&0111 == 0 {
			cb(os.ErrPermission)
			return
		}
		cb(nil)
	})
}

func CopyFileImpl(src string, dest string, mode int64, cb func(any, any) any) {
	asyncRun(func() {
		if mode&1 != 0 { // COPYFILE_EXCL
			if _, err := os.Stat(dest); err == nil {
				cb(os.ErrExist, nil)
				return
			}
		}
		data, err := os.ReadFile(src)
		if err != nil {
			cb(err, nil)
			return
		}
		err = os.WriteFile(dest, data, 0644)
		cb(err, nil)
	})
}

func MkdtempImpl(prefix string, _ string, cb func(any, any) any) {
	asyncRun(func() {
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
			cb(err, nil)
		} else {
			cb(nil, name)
		}
	})
}

func RenameImpl(oldPath string, newPath string, cb func(any, any) any) {
	asyncRun(func() {
		cb(os.Rename(oldPath, newPath), nil)
	})
}

func TruncateImpl(path string, length int64, cb func(any, any) any) {
	asyncRun(func() {
		cb(os.Truncate(path, length), nil)
	})
}

func ChownImpl(path string, uid int64, gid int64, cb func(any, any) any) {
	asyncRun(func() {
		cb(os.Chown(path, int(uid), int(gid)), nil)
	})
}

func ChmodImpl(path string, mode any, cb func(any, any) any) {
	asyncRun(func() {
		permissions, err := strconv.ParseUint(gopurs_runtime.Unbox[string](mode), 8, 32)
		if err == nil {
			err = os.Chmod(path, os.FileMode(permissions))
		}
		cb(err, nil)
	})
}

func StatImpl(path string, cb func(any, any) any) {
	asyncRun(func() {
		info, err := os.Stat(path)
		if err != nil {
			// Match Node's missing-file marker while retaining the native cause.
			if os.IsNotExist(err) {
				err = fmt.Errorf("ENOENT: %w", err)
			}
			cb(err, nil)
		} else {
			cb(nil, info)
		}
	})
}

func LstatImpl(path string, cb func(any, any) any) {
	asyncRun(func() {
		info, err := os.Lstat(path)
		if err != nil {
			if os.IsNotExist(err) {
				err = fmt.Errorf("ENOENT: %w", err)
			}
			cb(err, nil)
		} else {
			cb(nil, info)
		}
	})
}

func LinkImpl(oldpath string, newpath string, cb func(any, any) any) {
	asyncRun(func() {
		cb(os.Link(oldpath, newpath), nil)
	})
}

func SymlinkImpl(target string, path string, _ string, cb func(any, any) any) {
	asyncRun(func() {
		cb(os.Symlink(target, path), nil)
	})
}

func ReadlinkImpl(path string, cb func(any, any) any) {
	asyncRun(func() {
		link, err := os.Readlink(path)
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, link)
		}
	})
}

func RealpathImpl(p string, _ any, cb func(any, any) any) {
	asyncRun(func() {
		resolved, err := filepath.EvalSymlinks(p)
		if err != nil {
			cb(err, nil)
			return
		}
		abs, err := filepath.Abs(resolved)
		if err != nil {
			cb(err, nil)
			return
		}
		cb(nil, abs)
	})
}

func UnlinkImpl(path string, cb func(any, any) any) {
	asyncRun(func() {
		cb(os.Remove(path), nil)
	})
}

func RmdirImpl(path string, _ any, cb func(any, any) any) {
	asyncRun(func() {
		cb(os.Remove(path), nil)
	})
}

func RmImpl(path string, opts any, cb func(any, any) any) {
	asyncRun(func() {
		recursive := false
		force := false
		if m := asyncExtractOptions(opts); m != nil {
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
					cb(err, nil)
					return
				}
			}
			cb(os.RemoveAll(path), nil)
			return
		}
		err := os.Remove(path)
		if err != nil && force && os.IsNotExist(err) {
			err = nil
		}
		cb(err, nil)
	})
}

func ReaddirImpl(path string, cb func(any, any) any) {
	asyncRun(func() {
		entries, err := os.ReadDir(path)
		if err != nil {
			cb(err, nil)
			return
		}
		names := make([]string, len(entries))
		for i, entry := range entries {
			names[i] = entry.Name()
		}
		cb(nil, names)
	})
}

func UtimesImpl(path string, atime int64, mtime int64, cb func(any, any) any) {
	asyncRun(func() {
		cb(os.Chtimes(path, time.Unix(atime, 0), time.Unix(mtime, 0)), nil)
	})
}

func AppendFileImpl(path string, content any, _ any, cb func(any, any) any) {
	asyncRun(func() {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			cb(err, nil)
			return
		}
		defer f.Close()
		_, err = f.Write(asyncExtractWriteBytes(content))
		cb(err, nil)
	})
}

func OpenImpl(path string, flags string, mode any, cb func(any, any) any) {
	asyncRun(func() {
		perm := uint32(0666)
		if m, ok := asyncNullableInt64(mode); ok {
			perm = uint32(m)
		}
		fd, err := syscall.Open(path, asyncParseFileFlags(flags), perm)
		if err != nil {
			cb(&os.PathError{Op: "open", Path: path, Err: err}, nil)
		} else {
			cb(nil, int64(fd))
		}
	})
}

func ReadImpl(fd int64, buffer []byte, offset int64, length int64, position any, cb func(any, any) any) {
	asyncRun(func() {
		dst := asyncSliceWindow(buffer, offset, length)
		var (
			n   int
			err error
		)
		if pos, ok := asyncNullableInt64(position); ok {
			n, err = syscall.Pread(int(fd), dst, pos)
		} else {
			n, err = syscall.Read(int(fd), dst)
		}
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, int64(n))
		}
	})
}

func WriteImpl(fd int64, buffer []byte, offset int64, length int64, position any, cb func(any, any) any) {
	asyncRun(func() {
		src := asyncSliceWindow(buffer, offset, length)
		var (
			n   int
			err error
		)
		if pos, ok := asyncNullableInt64(position); ok {
			n, err = syscall.Pwrite(int(fd), src, pos)
		} else {
			n, err = syscall.Write(int(fd), src)
		}
		if err != nil {
			cb(err, nil)
		} else {
			cb(nil, int64(n))
		}
	})
}

func CloseImpl(fd int64, cb func(any, any) any) {
	asyncRun(func() {
		cb(syscall.Close(int(fd)), nil)
	})
}
