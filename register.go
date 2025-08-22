package pkcs11

import (
	"go.k6.io/k6/js/modules"

	"github.com/grafana/xk6-pkcs11/pkg/k6"
)

func init() {
	modules.Register("k6/x/pkcs11", k6.New())
}