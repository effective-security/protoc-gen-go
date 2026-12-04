package e2e_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/effective-security/metrics"
	"github.com/effective-security/porto/restserver"
	"github.com/effective-security/porto/restserver/telemetry"
	"github.com/effective-security/porto/xhttp/httperror"
	"github.com/effective-security/porto/xhttp/marshal"
	"github.com/effective-security/protoc-gen-go/e2e"
	"github.com/effective-security/protoc-gen-go/e2e/httppb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"
)

const statusRoute = "/e2e.Status/:action"

// statusServer serves Version; the other methods are not called.
type statusServer struct {
	e2e.StatusServer
}

func (statusServer) Version(context.Context, *emptypb.Empty) (*e2e.ServerVersion, error) {
	return &e2e.ServerVersion{Build: "1.2.3"}, nil
}

// TestHTTPHandlerRouteMetrics serves a generated handler on its wildcard
// route behind porto's Router and request metrics, and checks that every
// request is labelled by the method it reached, or unknown for an
// undeclared one, and never by the route template. It installs a
// process-global metrics sink, so it must not run in parallel.
func TestHTTPHandlerRouteMetrics(t *testing.T) {
	im := metrics.NewInmemSink(time.Minute, 5*time.Minute)
	mcfg := metrics.DefaultConfig("e2e")
	mcfg.EnableRuntimeMetrics = false
	_, err := metrics.NewGlobal(mcfg, im)
	require.NoError(t, err)

	checkAccess := func(_ context.Context, _ any, action string) error {
		if action == e2e.Status_Server_FullMethodName {
			return httperror.Forbidden("denied")
		}
		return nil
	}
	notFound := func(w http.ResponseWriter, r *http.Request) {
		marshal.WriteJSON(w, r, httperror.NotFound("URL: %s", r.URL.Path))
	}
	router := restserver.NewRouter(notFound)
	router.POST(statusRoute, httppb.GetStatusHTTPHandler(statusServer{}, checkAccess))
	h := telemetry.NewRequestMetrics(router.Handler())

	tcases := []struct {
		path   string
		body   string
		status int
	}{
		{e2e.Status_Version_FullMethodName, `{}`, http.StatusOK},
		{e2e.Status_Version_FullMethodName, `{}`, http.StatusOK},
		{e2e.Status_Version_FullMethodName, `{bad`, http.StatusBadRequest},
		{e2e.Status_Server_FullMethodName, `{}`, http.StatusForbidden},
		{"/e2e.Status/Undeclared", `{}`, http.StatusNotFound},
		{statusRoute, `{}`, http.StatusNotFound},
	}
	for _, tc := range tcases {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body)))
		assert.Equal(t, tc.status, w.Code, "%s %s", tc.path, w.Body.String())
	}

	counters := map[string]int{}
	for _, interval := range im.Data() {
		for k, v := range interval.Counters {
			counters[k] += v.Count
		}
	}
	assert.Equal(t, map[string]int{
		"e2e_http_requests_role;verb=POST;status=200;uri=/e2e.Status/Version;role=guest": 2,
		"e2e_http_requests_role;verb=POST;status=400;uri=/e2e.Status/Version;role=guest": 1,
		"e2e_http_requests_role;verb=POST;status=403;uri=/e2e.Status/Server;role=guest":  1,
		"e2e_http_requests_role;verb=POST;status=404;uri=unknown;role=guest":             2,
	}, counters)
}
