package coresignal

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

var errNetwork = errors.New("tests must not reach the network: use an httptest server")

type dialFunc func(ctx context.Context, network, address string) (net.Conn, error)

func loopbackOnly(next dialFunc) dialFunc {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
			return nil, errNetwork
		}
		return next(ctx, network, address)
	}
}

func TestMain(m *testing.M) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	next := transport.DialContext
	if next == nil {
		next = (&net.Dialer{}).DialContext
	}
	transport.DialContext = loopbackOnly(next)
	transport.Proxy = nil
	http.DefaultTransport = transport
	jitter = func() float64 { return 1 }
	os.Exit(m.Run())
}

func noContentServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	return server
}

func getStatus(t *testing.T, client *http.Client, url string) int {
	t.Helper()
	response, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	return response.StatusCode
}

func TestAnHTTPTestServerIsReachable(t *testing.T) {
	server := noContentServer(t)

	if status := getStatus(t, http.DefaultClient, server.URL); status != http.StatusNoContent {
		t.Fatalf("status %d, want %d", status, http.StatusNoContent)
	}
}

func TestLocalhostIsReachable(t *testing.T) {
	server := noContentServer(t)
	url := strings.Replace(server.URL, "127.0.0.1", "localhost", 1)

	if status := getStatus(t, http.DefaultClient, url); status != http.StatusNoContent {
		t.Fatalf("status %d, want %d", status, http.StatusNoContent)
	}
}

func TestTheNetworkIsRefused(t *testing.T) {
	response, err := http.Get("https://api.example.com/")
	if err == nil {
		response.Body.Close()
	}

	if !errors.Is(err, errNetwork) {
		t.Fatalf("got %v, want %v", err, errNetwork)
	}
}

func TestTheDefaultTransportUsesNoProxy(t *testing.T) {
	if http.DefaultTransport.(*http.Transport).Proxy != nil {
		t.Fatal("a proxy from the environment would carry requests past the loopback guard")
	}
}

func TestAClientBuiltFromTheDefaultTransportStillRefusesTheNetwork(t *testing.T) {
	client := &http.Client{Transport: http.DefaultTransport.(*http.Transport).Clone()}

	response, err := client.Get("https://api.example.com/")
	if err == nil {
		response.Body.Close()
	}

	if !errors.Is(err, errNetwork) {
		t.Fatalf("got %v, want %v", err, errNetwork)
	}
}
