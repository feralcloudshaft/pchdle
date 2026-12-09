// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package socket

import (
	"io"
	"os"

	"github.com/google/go-tpm/tpmutil"
)

func newSocket(path string) (io.ReadWriteCloser, error) {
	if path == "" {
		return nil, ErrNotAvailable
	}
	fi, err := os.Stat(path)
	if err != nil { // TODO(hs): handle specific errors here?
		return nil, err
	}
	if fi.Mode()&os.ModeSocket != 0 {
		return tpmutil.NewEmulatorReadWriteCloser(path), nil
	}
	return nil, ErrNotAvailable
}
