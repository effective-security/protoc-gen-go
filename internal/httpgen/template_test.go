package httpgen

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// The handler records the method a request reached as the route of the
// request metrics, or telemetry.UnknownRoute for an undeclared one, before
// it decodes the body and checks access, so malformed requests and denials
// are labelled by method too and the router's "/pkg.Service/:action"
// template is never recorded.
func TestHTTPHandlerRecordsMethodAsRoute(t *testing.T) {
	fd := protodesc.ToFileDescriptorProto(grpc_health_v1.File_grpc_health_v1_health_proto)
	plugin, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{fd.GetName()},
		ProtoFile:      []*descriptorpb.FileDescriptorProto{fd},
		Parameter:      proto.String(""),
	})
	require.NoError(t, err)

	var buf bytes.Buffer
	err = ApplyTemplate(&buf, plugin.FilesByPath[fd.GetName()], Options{Package: "httppb", PbPackage: "pb"})
	require.NoError(t, err)
	code := buf.String()

	assert.Contains(t, code, `"github.com/effective-security/porto/restserver/telemetry"`)
	assert.Contains(t, code, "route := telemetry.UnknownRoute")
	declared := strings.Index(code, "if pb.GetMethodInfo(action) != nil {")
	unmarshal := strings.Index(code, "pb.UnmarshalRequest(w, r)")
	setRoute := strings.Index(code, "telemetry.SetRoute(r.Context(), route)")
	accessCheck := strings.Index(code, "withAccessCheck(ctx, req, action)")
	require.NotEqual(t, -1, declared)
	require.NotEqual(t, -1, unmarshal)
	require.NotEqual(t, -1, setRoute)
	require.NotEqual(t, -1, accessCheck)
	assert.Less(t, declared, setRoute)
	assert.Less(t, setRoute, unmarshal)
	assert.Less(t, setRoute, accessCheck)
}
