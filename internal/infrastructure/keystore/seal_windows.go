package keystore

import (
	"bytes"
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var errEmpty = errors.New("there is nothing to protect or to open")

// seal encrypts data with the Windows data protection of the signed-in user.
func seal(data []byte) ([]byte, error) {
	return protect(data, func(in, out *windows.DataBlob) error {
		return windows.CryptProtectData(in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, out)
	})
}

// open undoes seal, for the same user only.
func open(sealed []byte) ([]byte, error) {
	return protect(sealed, func(in, out *windows.DataBlob) error {
		return windows.CryptUnprotectData(in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, out)
	})
}

func protect(data []byte, call func(in, out *windows.DataBlob) error) ([]byte, error) {
	if len(data) == 0 {
		return nil, errEmpty
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	if err := call(&in, &out); err != nil {
		return nil, err
	}
	// Windows sets the answer aside; it is copied, then wiped and given back.
	answer := unsafe.Slice(out.Data, out.Size)
	got := bytes.Clone(answer)
	clear(answer)
	_, err := windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return got, err
}
