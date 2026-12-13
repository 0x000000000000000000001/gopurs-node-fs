package constants

// Access mode constants (identical on POSIX macOS and Linux).
var (
	F_OK int64 = 0
	R_OK int64 = 4
	W_OK int64 = 2
	X_OK int64 = 1
)

// CopyFile mode bitflags (libuv constants, identical on macOS and Linux).
var (
	CopyFile_EXCL          int64 = 1
	CopyFile_FICLONE       int64 = 2
	CopyFile_FICLONE_FORCE int64 = 4
)

func AppendCopyMode(l int64, r int64) int64 {
	return l | r
}
