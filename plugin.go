// Package env serves the capability type `env`: a variable of the environment.
//
// cmd/serve starts the server as a process of its own. A charly binary that carries the plugin calls NewServer in
// its own process (D-CORE-4, D-PROTO-3).
package env

import (
	"context"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewTypeServer("github.com/opencharly/plugin-env", "env", bind)
}

// bind answers the value of the variable (D-CAP-4): what the providing node sets, or the `default:` of a use that no
// node sets (D-CAP-1).
func bind(_ context.Context, in spec.BindInput) (spec.Opaque, error) {
	if in.Provide != nil {
		return spec.Opaque{"value": in.Provide.Config["value"]}, nil
	}
	if value, ok := in.Need.Config["default"]; ok {
		return spec.Opaque{"value": value}, nil
	}
	return nil, callerror.Errorf("invalid", "no node sets %s, and it has no default", in.Need.Name)
}
