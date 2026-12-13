package stats

import (
	"os"
	"syscall"
)

func sysStat(info os.FileInfo) (*syscall.Stat_t, bool) {
	if info == nil {
		return nil, false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	return st, ok && st != nil
}

func ShowStatsObj(info os.FileInfo) string {
	return info.Name()
}

func IsFileImpl(info os.FileInfo) bool {
	return info.Mode().IsRegular()
}

func IsDirectoryImpl(info os.FileInfo) bool {
	return info.IsDir()
}

func IsBlockDeviceImpl(info os.FileInfo) bool {
	return (info.Mode()&os.ModeDevice) != 0 && (info.Mode()&os.ModeCharDevice) == 0
}

func IsCharacterDeviceImpl(info os.FileInfo) bool {
	return (info.Mode() & os.ModeCharDevice) != 0
}

func IsFIFOImpl(info os.FileInfo) bool {
	return (info.Mode() & os.ModeNamedPipe) != 0
}

func IsSocketImpl(info os.FileInfo) bool {
	return (info.Mode() & os.ModeSocket) != 0
}

func IsSymbolicLinkImpl(info os.FileInfo) bool {
	return (info.Mode() & os.ModeSymlink) != 0
}

func DevImpl(info os.FileInfo) float64 {
	if st, ok := sysStat(info); ok {
		return float64(st.Dev)
	}
	return 0
}

func InodeImpl(info os.FileInfo) float64 {
	if st, ok := sysStat(info); ok {
		return float64(st.Ino)
	}
	return 0
}

func ModeImpl(info os.FileInfo) float64 {
	if st, ok := sysStat(info); ok {
		return float64(st.Mode)
	}
	return float64(info.Mode())
}

func NlinkImpl(info os.FileInfo) float64 {
	if st, ok := sysStat(info); ok {
		return float64(st.Nlink)
	}
	return 0
}

func UidImpl(info os.FileInfo) float64 {
	if st, ok := sysStat(info); ok {
		return float64(st.Uid)
	}
	return 0
}

func GidImpl(info os.FileInfo) float64 {
	if st, ok := sysStat(info); ok {
		return float64(st.Gid)
	}
	return 0
}

func RdevImpl(info os.FileInfo) float64 {
	if st, ok := sysStat(info); ok {
		return float64(st.Rdev)
	}
	return 0
}

func SizeImpl(info os.FileInfo) float64 {
	return float64(info.Size())
}

func BlkSizeImpl(info os.FileInfo) float64 {
	if st, ok := sysStat(info); ok {
		return float64(st.Blksize)
	}
	return 0
}

func BlocksImpl(info os.FileInfo) float64 {
	if st, ok := sysStat(info); ok {
		return float64(st.Blocks)
	}
	return 0
}

func AccessedTimeMsImpl(info os.FileInfo) float64 {
	return float64(info.ModTime().UnixMilli())
}

func ModifiedTimeMsImpl(info os.FileInfo) float64 {
	return float64(info.ModTime().UnixMilli())
}

func StatusChangedTimeMsImpl(info os.FileInfo) float64 {
	return float64(info.ModTime().UnixMilli())
}

func BirthtimeMsImpl(info os.FileInfo) float64 {
	return float64(info.ModTime().UnixMilli())
}

func AccessedTimeImpl(info os.FileInfo) Date {
	return Data_JSDate_FromTime(float64(info.ModTime().UnixMilli()))
}

func ModifiedTimeImpl(info os.FileInfo) Date {
	return Data_JSDate_FromTime(float64(info.ModTime().UnixMilli()))
}

func StatusChangedTimeImpl(info os.FileInfo) Date {
	return Data_JSDate_FromTime(float64(info.ModTime().UnixMilli()))
}

func BirthTimeImpl(info os.FileInfo) Date {
	return Data_JSDate_FromTime(float64(info.ModTime().UnixMilli()))
}
