// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build nocloudkms

package cloudkms

import (
	"context"
	"os"
	"path/filepath"

	"github.com/pkg/errors"

	"go.step.sm/crypto/kms/apiv1"
)

func init() {
	apiv1.Register(apiv1.CloudKMS, func(ctx context.Context, opts apiv1.Options) (apiv1.KeyManager, error) {
		name := filepath.Base(os.Args[0])
		return nil, errors.Errorf("unsupported kms type 'cloudkms': %s is compiled without Google Cloud Key Management support", name)
	})
}
