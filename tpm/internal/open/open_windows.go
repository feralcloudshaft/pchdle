// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build windows

package open

import (
	"io"

	"github.com/google/go-tpm/legacy/tpm2"
)

func open(_ string) (io.ReadWriteCloser, error) {
	return tpm2.OpenTPM()
}
