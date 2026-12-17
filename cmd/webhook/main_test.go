package main

import (
	"net/http"
	"testing"
)

func TestNewHTTPClientSupportsProxy(t *testing.T) {
	t.Parallel()

	transport, ok := newHTTPClient().Transport.(*http.Transport)
	if !ok {
		t.Fatal("expected an *http.Transport")
	}

	// A nil Proxy means that HTTP_PROXY, HTTPS_PROXY and NO_PROXY are ignored.
	if transport.Proxy == nil {
		t.Fatal("expected the transport to support proxy environment variables")
	}
}
