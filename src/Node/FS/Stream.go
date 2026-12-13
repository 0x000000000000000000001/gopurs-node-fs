package stream

import "os"

func CreateWriteStreamImpl(filepath string) any {
	f, err := os.OpenFile(filepath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	return Node_Stream_CreateNativeWritable(f, err)
}

func CreateWriteStreamOptsImpl(filepath string, _ any) any {
	f, err := os.OpenFile(filepath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	return Node_Stream_CreateNativeWritable(f, err)
}

func FdCreateWriteStreamImpl(fd int64) any {
	f := os.NewFile(uintptr(fd), "")
	return Node_Stream_CreateNativeWritable(f, nil)
}

func FdCreateWriteStreamOptsImpl(fd int64, _ any) any {
	f := os.NewFile(uintptr(fd), "")
	return Node_Stream_CreateNativeWritable(f, nil)
}

func CreateReadStreamImpl(filepath string) any {
	f, err := os.Open(filepath)
	return Node_Stream_CreateNativeReadable(f, err)
}

func CreateReadStreamOptsImpl(filepath string, _ any) any {
	f, err := os.Open(filepath)
	return Node_Stream_CreateNativeReadable(f, err)
}

func FdCreateReadStreamImpl(fd int64) any {
	f := os.NewFile(uintptr(fd), "")
	return Node_Stream_CreateNativeReadable(f, nil)
}

func FdCreateReadStreamOptsImpl(fd int64, _ any) any {
	f := os.NewFile(uintptr(fd), "")
	return Node_Stream_CreateNativeReadable(f, nil)
}
