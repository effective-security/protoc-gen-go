package e2e

// The generated *.pb.go files in this folder are not committed (see .gitignore),
// so `go mod tidy` run on a clean checkout (for example by dependabot) would drop
// the modules they depend on from go.mod/go.sum, and `go vet` fails after `make proto`.
// The blank imports below keep those dependencies pinned in go.mod and go.sum.
import (
	_ "github.com/effective-security/porto/pkg/retriable"
	_ "github.com/effective-security/porto/restserver"
	_ "github.com/effective-security/porto/restserver/telemetry"
	_ "github.com/effective-security/porto/xhttp/correlation"
	_ "github.com/effective-security/porto/xhttp/httperror"
	_ "github.com/effective-security/porto/xhttp/marshal"
	_ "github.com/effective-security/x/enum"
	_ "google.golang.org/genproto/googleapis/api/annotations"
	_ "google.golang.org/grpc"
)
