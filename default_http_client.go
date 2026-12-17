// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package turbopuffer

import (
	"net/http"
	"sync"
	"time"
)

// defaultResponseHeaderTimeout bounds the time between a fully written request
// and the server's response headers. It does not apply to the response body,
// so long-running streams are unaffected. Without this, a server that accepts
// the connection but never responds would hang the request indefinitely.
const defaultResponseHeaderTimeout = 10 * time.Minute

// defaultMaxIdleConnsPerHost is the number of idle keep-alive connections the
// default transport keeps per host. The stdlib default of 2 means that any
// concurrency above 2 closes connections as soon as they go idle, so later
// requests pay for a new TCP and TLS handshake.
const defaultMaxIdleConnsPerHost = 100

var (
	defaultHTTPClientMu     sync.Mutex
	defaultHTTPClientSource *http.Transport
	defaultHTTPClientShared *http.Client
)

// defaultHTTPClient returns an [*http.Client] used when the caller does not
// supply one via [option.WithHTTPClient]. When [http.DefaultTransport] is the
// stdlib [*http.Transport], it is cloned, a [http.Transport.ResponseHeaderTimeout]
// is set so stuck connections fail fast instead of compounding across retries,
// and the idle connection limit per host is raised. The clone is shared by every
// client built from it, so they share one connection pool. If
// [http.DefaultTransport] has been wrapped (for example by otelhttp for
// distributed tracing), the wrapping is preserved and the header timeout is
// skipped.
func defaultHTTPClient() *http.Client {
	t, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return &http.Client{Transport: http.DefaultTransport}
	}

	defaultHTTPClientMu.Lock()
	defer defaultHTTPClientMu.Unlock()

	// Rebuild if http.DefaultTransport was replaced since the shared client was built.
	if defaultHTTPClientShared == nil || defaultHTTPClientSource != t {
		clone := t.Clone()
		clone.ResponseHeaderTimeout = defaultResponseHeaderTimeout
		if clone.MaxIdleConnsPerHost < defaultMaxIdleConnsPerHost {
			clone.MaxIdleConnsPerHost = defaultMaxIdleConnsPerHost
		}
		defaultHTTPClientSource = t
		defaultHTTPClientShared = &http.Client{Transport: clone}
	}
	return defaultHTTPClientShared
}
