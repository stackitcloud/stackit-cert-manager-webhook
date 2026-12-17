package main

import (
	"net"
	"net/http"
	"os"
	"time"

	"github.com/cert-manager/cert-manager/pkg/acme/webhook/cmd"
	"github.com/stackitcloud/stackit-cert-manager-webhook/internal/repository"
	"github.com/stackitcloud/stackit-cert-manager-webhook/internal/resolver"
	"go.uber.org/zap"
)

// GroupName is the K8s API group.
var GroupName = os.Getenv("GROUP_NAME")

func main() {
	if GroupName == "" {
		panic("GROUP_NAME must be specified")
	}

	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}

	// This will register our custom DNS provider with the webhook serving
	// library, making it available as an API under the provided GroupName.
	// You can register multiple DNS provider implementations with a single
	// webhook, where the Name() method will be used to disambiguate between
	// the different implementations.

	httpClient := newHTTPClient()

	cmd.RunWebhookServer(
		GroupName,
		resolver.NewResolver(
			httpClient,
			logger,
			repository.NewZoneRepositoryFactory(),
			repository.NewRRSetRepositoryFactory(),
			resolver.NewSecretFetcher(),
			resolver.NewConfigProvider(),
		),
	)
}

// newHTTPClient returns the HTTP client used for the STACKIT APIs. It is based on
// http.DefaultTransport to keep the Go defaults, such as proxy support through
// HTTP_PROXY, HTTPS_PROXY and NO_PROXY, and only tightens timeouts and pool limits.
func newHTTPClient() *http.Client {
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment}
	if defaultTransport, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = defaultTransport.Clone()
	}

	transport.DialContext = (&net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext
	transport.TLSHandshakeTimeout = 5 * time.Second
	transport.ResponseHeaderTimeout = 10 * time.Second
	transport.IdleConnTimeout = 30 * time.Second
	transport.MaxIdleConns = 100
	transport.MaxIdleConnsPerHost = 10

	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}
}
