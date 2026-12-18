package coresignal

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

const testKey = "test-key"

type roundTripFunc func(request *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func fakeResponse(request *http.Request, status int, header http.Header, body string) *http.Response {
	if header == nil {
		header = http.Header{}
	}
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    request,
	}
}

type script struct {
	steps    []func(request *http.Request) (*http.Response, error)
	requests []*http.Request
}

func (s *script) RoundTrip(request *http.Request) (*http.Response, error) {
	s.requests = append(s.requests, request)
	if len(s.requests) > len(s.steps) {
		return nil, errors.New("no reply left in the script")
	}
	return s.steps[len(s.requests)-1](request)
}

func status(code int, header http.Header, body string) func(*http.Request) (*http.Response, error) {
	return func(request *http.Request) (*http.Response, error) {
		return fakeResponse(request, code, header, body), nil
	}
}

func failure(err error) func(*http.Request) (*http.Response, error) {
	return func(*http.Request) (*http.Response, error) {
		return nil, err
	}
}

func scriptedClient(t *testing.T, steps []func(*http.Request) (*http.Response, error), options ...Option) (
	*Client, *script,
) {
	t.Helper()
	transport := &script{steps: steps}
	settings := append([]Option{
		WithAPIKey(testKey),
		WithBaseURL("https://api.example.com"),
		WithHTTPClient(&http.Client{Transport: transport}),
	}, options...)
	client, err := NewClient(settings...)
	if err != nil {
		t.Fatal(err)
	}
	return client, transport
}

func serverClient(t *testing.T, handler http.HandlerFunc, options ...Option) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := NewClient(append([]Option{WithAPIKey(testKey), WithBaseURL(server.URL)}, options...)...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func closedAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}

func collectOne(client *Client, options ...RequestOption) (*Response[MultiSourceCompanyResponseModel], error) {
	return client.CompanyMultiSource.CollectByID(context.Background(), 1, nil, options...)
}

func TestNewClientReadsTheAPIKeyFromTheEnvironment(t *testing.T) {
	t.Setenv(apiKeyEnvVar, " key-from-environment \n")
	var received string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		received = request.Header.Get("apikey")
		writer.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := collectOne(client); err != nil {
		t.Fatal(err)
	}

	if received != "key-from-environment" {
		t.Fatalf("apikey %q, want the trimmed key from the environment", received)
	}
}

func TestWithAPIKeyWinsOverTheEnvironment(t *testing.T) {
	t.Setenv(apiKeyEnvVar, "key-from-environment")
	var received string
	client := serverClient(t, func(writer http.ResponseWriter, request *http.Request) {
		received = request.Header.Get("apikey")
		writer.WriteHeader(http.StatusOK)
	})

	if _, err := collectOne(client); err != nil {
		t.Fatal(err)
	}

	if received != testKey {
		t.Fatalf("apikey %q, want %q", received, testKey)
	}
}

func TestNewClientRefusesAMissingAPIKey(t *testing.T) {
	t.Setenv(apiKeyEnvVar, "")

	for _, options := range [][]Option{nil, {WithAPIKey("  ")}} {
		_, err := NewClient(options...)

		if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), apiKeyEnvVar) {
			t.Fatalf("got %v, want an invalid argument naming %s", err, apiKeyEnvVar)
		}
	}
}

func TestNewClientRefusesAnAPIKeyAHeaderCannotCarry(t *testing.T) {
	for _, key := range []string{"secret key", "secret\nkey", "sécret"} {
		_, err := NewClient(WithAPIKey(key))

		if !errors.Is(err, ErrInvalidArgument) || strings.Contains(err.Error(), key) {
			t.Fatalf("got %v for %q, want an invalid argument without the key", err, key)
		}
	}
}

func TestNewClientRefusesSettingsOutOfRange(t *testing.T) {
	cases := map[string]Option{
		"zero timeout":         WithTimeout(0),
		"negative timeout":     WithTimeout(-time.Second),
		"negative max retries": WithMaxRetries(-1),
		"another scheme":       WithBaseURL("ftp://api.example.com"),
		"no host":              WithBaseURL("https://"),
		"credentials":          WithBaseURL("https://user:secret@example.com"),
		"query":                WithBaseURL("https://api.example.com?region=eu"),
		"fragment":             WithBaseURL("https://api.example.com#top"),
		"not a URL":            WithBaseURL("api.example.com"),
		"unparsable port":      WithBaseURL("https://api.example.com:port"),
	}
	for name, option := range cases {
		t.Run(name, func(t *testing.T) {
			client, err := NewClient(WithAPIKey(testKey), option)

			if client != nil || !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("got %v, %v, want an invalid argument", client, err)
			}
		})
	}
}

func TestNewClientSkipsNilOptions(t *testing.T) {
	if _, err := NewClient(nil, WithAPIKey(testKey), nil); err != nil {
		t.Fatal(err)
	}
}

func TestEveryRequestIdentifiesTheSDK(t *testing.T) {
	var header http.Header
	var framing []string
	var length int64
	client := serverClient(t, func(writer http.ResponseWriter, request *http.Request) {
		header = request.Header.Clone()
		framing, length = request.TransferEncoding, request.ContentLength
		writer.WriteHeader(http.StatusOK)
	})

	if _, err := collectOne(client); err != nil {
		t.Fatal(err)
	}

	agent := regexp.MustCompile(`^coresignal-sdk-go/` + regexp.QuoteMeta(Version) + ` go/\d+\.\d+$`)
	if header.Get("apikey") != testKey || header.Get("x-request-source") != "sdk_go" ||
		!agent.MatchString(header.Get("User-Agent")) || header.Get("Accept") != "application/json" {
		t.Fatalf("headers %v do not identify the SDK", header)
	}
	if header.Get("Content-Type") != "" || header.Get("Content-Length") != "" || framing != nil || length != 0 {
		t.Fatalf("a request without a body sent %v, transfer encoding %v, length %d", header, framing, length)
	}
}

func TestRequestsGoUnderCdapiOfTheBaseURL(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		paths = append(paths, request.URL.Path)
		writer.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	for _, baseURL := range []string{server.URL, server.URL + "/", server.URL + "//"} {
		client, err := NewClient(WithAPIKey(testKey), WithBaseURL(baseURL))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := collectOne(client); err != nil {
			t.Fatal(err)
		}
	}

	for _, path := range paths {
		if path != "/cdapi/v2/company_multi_source/collect/1" {
			t.Fatalf("path %q", path)
		}
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	var keys atomic.Int32
	elsewhere := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("apikey") != "" {
			keys.Add(1)
		}
		writer.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(elsewhere.Close)
	client := serverClient(t, func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, elsewhere.URL, http.StatusFound)
	})

	_, err := collectOne(client)

	apiError, ok := errors.AsType[*APIError](err)
	if !ok || apiError.StatusCode != http.StatusFound {
		t.Fatalf("got %v, want the 302 as an APIError", err)
	}
	if keys.Load() != 0 {
		t.Fatal("the API key went to the redirect's host")
	}
}

func TestWithHTTPClientSendsTheRequestsAndStaysUnchanged(t *testing.T) {
	sent := 0
	own := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		sent++
		return fakeResponse(request, http.StatusOK, nil, `{"id": 1}`), nil
	})}
	client, err := NewClient(WithAPIKey(testKey), WithHTTPClient(own))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := collectOne(client); err != nil {
		t.Fatal(err)
	}

	if sent != 1 || own.CheckRedirect != nil {
		t.Fatalf("sent %d requests, CheckRedirect changed: %v", sent, own.CheckRedirect != nil)
	}
}

func TestTheDefaultClientRefusesTheNetwork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, err := NewClient(WithAPIKey(testKey), WithBaseURL("https://api.example.com/"))
		if err != nil {
			t.Fatal(err)
		}

		_, err = collectOne(client)

		transportError, ok := errors.AsType[*TransportError](err)
		if !ok || !errors.Is(err, errNetwork) || transportError.Attempts != 3 {
			t.Fatalf("got %v, want 3 attempts refused by the test guard before connecting", err)
		}
	})
}

func TestTheClientsOwnTransportSpeaksHTTP1ToAServerThatOffersHTTP2(t *testing.T) {
	seen := make(chan string, 3)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		seen <- fmt.Sprintf("%s %s %d", request.Method, request.Proto, request.ContentLength)
		_, _ = io.WriteString(writer, `{"id": 1}`)
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	t.Cleanup(server.Close)
	if status := getStatus(t, server.Client(), server.URL); status != http.StatusOK {
		t.Fatalf("the test server answered %d", status)
	}
	transport := defaultTransport().(*http.Transport)
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	}
	transport.TLSClientConfig.RootCAs = server.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	t.Cleanup(transport.CloseIdleConnections)
	client, err := NewClient(WithAPIKey(testKey), WithBaseURL(server.URL),
		WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil {
		t.Fatal(err)
	}

	_, collectErr := collectOne(client)
	_, searchErr := client.CompanyMultiSource.SearchESDSL(context.Background(), map[string]any{}, nil)

	close(seen)
	var protocols []string
	for protocol := range seen {
		protocols = append(protocols, protocol)
	}
	want := []string{"GET HTTP/2.0 0", "GET HTTP/1.1 0", "POST HTTP/1.1 12"}
	if collectErr != nil || searchErr != nil || !slices.Equal(protocols, want) {
		t.Fatalf("the server got %v, %v, %v, want %v", protocols, collectErr, searchErr, want)
	}
	if transport.MaxIdleConnsPerHost != transport.MaxIdleConns || transport.MaxIdleConns == 0 {
		t.Fatalf("the transport keeps %d idle connections to the API of %d in all, want all of them",
			transport.MaxIdleConnsPerHost, transport.MaxIdleConns)
	}
}

func TestADefaultTransportThatDialsTLSItselfKeepsTheProtocolItsDialerAgrees(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	seen := make(chan string, 1)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		seen <- request.Proto
		_, _ = io.WriteString(writer, `{"id": 1}`)
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	t.Cleanup(server.Close)
	dialing := original.(*http.Transport).Clone()
	dialing.DialTLSContext = (&tls.Dialer{Config: &tls.Config{
		RootCAs:    server.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs,
		NextProtos: []string{"h2", "http/1.1"},
	}}).DialContext
	http.DefaultTransport = dialing
	client, err := NewClient(WithAPIKey(testKey), WithBaseURL(server.URL), WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.CloseIdleConnections)

	_, err = collectOne(client)

	if err != nil {
		t.Fatalf("got %v, want the request to work over the protocol the TLS dialer agreed", err)
	}
	if protocol := <-seen; protocol != "HTTP/2.0" {
		t.Fatalf("the server got %s, want the HTTP/2.0 the TLS dialer agreed", protocol)
	}
}

func TestTheClientsOwnTransportKeepsItsIdleConnectionsUnlessTheDefaultTransportSetsThem(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	settings := []struct{ inAll, perHost, want int }{
		{inAll: 100, perHost: 0, want: 100},
		{inAll: 10, perHost: 0, want: 10},
		{inAll: 0, perHost: 0, want: 100},
		{inAll: 100, perHost: 5, want: 5},
		{inAll: 100, perHost: -1, want: -1},
	}

	for _, setting := range settings {
		http.DefaultTransport = &http.Transport{MaxIdleConns: setting.inAll, MaxIdleConnsPerHost: setting.perHost}

		if got := defaultTransport().(*http.Transport).MaxIdleConnsPerHost; got != setting.want {
			t.Errorf("with %d idle connections in all and %d per host, the client keeps %d per host, want %d",
				setting.inAll, setting.perHost, got, setting.want)
		}
	}
}

func TestTheDefaultTransportCapsConnectingAt10Seconds(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	synctest.Test(t, func(t *testing.T) {
		var deadlines []time.Time
		recording := original.(*http.Transport).Clone()
		recording.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			deadline, _ := ctx.Deadline()
			deadlines = append(deadlines, deadline)
			return nil, errNetwork
		}
		http.DefaultTransport = recording
		dial := defaultTransport().(*http.Transport).DialContext
		soon, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		_, plain := dial(context.Background(), "tcp", "127.0.0.1:1")
		_, early := dial(soon, "tcp", "127.0.0.1:1")

		now := time.Now()
		if !errors.Is(plain, errNetwork) || !errors.Is(early, errNetwork) || len(deadlines) != 2 ||
			!deadlines[0].Equal(now.Add(10*time.Second)) || !deadlines[1].Equal(now.Add(time.Second)) {
			t.Fatalf("dial deadlines %v, want 10 seconds from now, or sooner when the context says so", deadlines)
		}
	})
}

func TestA429IsRetriedAfterTheBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusTooManyRequests, nil, ""),
			status(http.StatusServiceUnavailable, nil, ""),
			status(http.StatusOK, nil, `{"id": 1}`),
		})
		start := time.Now()

		response, err := collectOne(client)

		if err != nil || response.Attempts != 3 || time.Since(start) != 1500*time.Millisecond {
			t.Fatalf("got %v after %v, want 3 attempts after 0.5 and 1 second", err, time.Since(start))
		}
	})
}

func TestRetryAfterWinsOverTheBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusTooManyRequests, http.Header{"Retry-After": {"2"}}, ""),
			status(http.StatusOK, nil, `{"id": 1}`),
		})
		start := time.Now()

		if _, err := collectOne(client); err != nil || time.Since(start) != 2*time.Second {
			t.Fatalf("got %v after %v, want a retry after 2 seconds", err, time.Since(start))
		}
	})
}

func TestARetryAfterOverAMinuteIsReturnedAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusTooManyRequests, http.Header{"Retry-After": {"61"}}, `{"detail": "Too many requests"}`),
		})

		_, err := collectOne(client)

		rateLimit, ok := errors.AsType[*RateLimitError](err)
		if !ok || rateLimit.Attempts != 1 || rateLimit.RetryAfter == nil || *rateLimit.RetryAfter != 61*time.Second {
			t.Fatalf("got %v, want a rate limit error asking to wait 61 seconds", err)
		}
	})
}

func TestStatusesThatMayHaveRunAreNotRetried(t *testing.T) {
	for _, code := range []int{400, 401, 402, 403, 404, 409, 422, 500, 502, 504} {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(code, nil, ""),
			status(http.StatusOK, nil, `{"id": 1}`),
		})

		_, err := collectOne(client)

		if apiError, ok := errors.AsType[*APIError](err); !ok || apiError.StatusCode != code ||
			len(transport.requests) != 1 {
			t.Fatalf("got %v after %d requests, want the %d at once", err, len(transport.requests), code)
		}
	}
}

func TestARefusedConnectionIsRetried(t *testing.T) {
	address := closedAddress(t)
	synctest.Test(t, func(t *testing.T) {
		client, err := NewClient(WithAPIKey(testKey), WithBaseURL("http://"+address), WithMaxRetries(1))
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()

		_, err = collectOne(client)

		transportError, ok := errors.AsType[*TransportError](err)
		if !ok || transportError.Attempts != 2 || time.Since(start) != 500*time.Millisecond {
			t.Fatalf("got %v after %v, want 2 refused attempts 0.5 seconds apart", err, time.Since(start))
		}
		if strings.Contains(transportError.Error(), testKey) {
			t.Fatal("the error contains the API key")
		}
	})
}

func TestAFailureAfterTheRequestWasSentIsNotRetried(t *testing.T) {
	for _, err := range []error{
		io.ErrUnexpectedEOF,
		&net.OpError{Op: "read", Net: "tcp", Err: errors.New("connection reset by peer")},
	} {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			failure(err),
			status(http.StatusOK, nil, `{"id": 1}`),
		})

		_, got := collectOne(client)

		if _, ok := errors.AsType[*TransportError](got); !ok || !errors.Is(got, err) || len(transport.requests) != 1 {
			t.Fatalf("got %v after %d requests, want %v at once", got, len(transport.requests), err)
		}
	}
}

func stall(connected bool) func(*http.Request) (*http.Response, error) {
	return func(request *http.Request) (*http.Response, error) {
		trace := httptrace.ContextClientTrace(request.Context())
		trace.GetConn(request.URL.Host)
		if connected {
			trace.GotConn(httptrace.GotConnInfo{})
		}
		<-request.Context().Done()
		return nil, context.Cause(request.Context())
	}
}

func stallUntilCanceled(request *http.Request) (*http.Response, error) {
	<-request.Context().Done()
	return nil, request.Context().Err()
}

func TestATimeoutReadsAsADeadlineWhateverTheTransportReturns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){stallUntilCanceled},
			WithTimeout(5*time.Second), WithMaxRetries(0))

		_, err := collectOne(client)

		transportError, ok := errors.AsType[*TransportError](err)
		if !ok || !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
			!strings.Contains(transportError.Message, "no answer from the API within 5s") {
			t.Fatalf("got %v, want no answer within 5s that reads as a deadline and not as a cancel", err)
		}
	})
}

func connectingThenFailing(err error, connected bool) func(*http.Request) (*http.Response, error) {
	return func(request *http.Request) (*http.Response, error) {
		trace := httptrace.ContextClientTrace(request.Context())
		trace.GetConn(request.URL.Host)
		if connected {
			trace.GotConn(httptrace.GotConnInfo{})
		}
		return nil, err
	}
}

func TestAnyFailureBeforeTheConnectionIsMadeIsRetried(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			connectingThenFailing(errors.New("net/http: TLS handshake timeout"), false),
			status(http.StatusOK, nil, `{"id": 1}`),
		})

		response, err := collectOne(client)

		if err != nil || response.Attempts != 2 {
			t.Fatalf("got %v, want a retry of the failed handshake", err)
		}
	})
}

func TestNoFailureAfterTheConnectionIsMadeIsRetried(t *testing.T) {
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
	for _, err := range []error{io.EOF, refused} {
		synctest.Test(t, func(t *testing.T) {
			client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
				connectingThenFailing(err, true),
				status(http.StatusOK, nil, `{"id": 1}`),
			})

			_, got := collectOne(client)

			if !errors.Is(got, err) || len(transport.requests) != 1 {
				t.Fatalf("got %v after %d requests, want %v at once", got, len(transport.requests), err)
			}
		})
	}
}

func serveUntilCollect(conn net.Conn, drop string, drops *atomic.Int32) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		request, err := http.ReadRequest(reader)
		if err != nil {
			return
		}
		if request.URL.Path == drop {
			drops.Add(1)
			return
		}
		if _, err := io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n"+
			"Content-Length: 9\r\n\r\n{\"id\": 1}"); err != nil {
			return
		}
	}
}

func TestAGetIsNeverSentTwiceWhenTheConnectionDrops(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var drops atomic.Int32
	accepted := make(chan struct{})
	go func() {
		defer close(accepted)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go serveUntilCollect(conn, "/cdapi/v2/company_multi_source/collect/2", &drops)
		}
	}()
	client, err := NewClient(WithAPIKey(testKey), WithBaseURL("http://"+listener.Addr().String()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		client.CloseIdleConnections()
		listener.Close()
		<-accepted
	})
	if _, err := collectOne(client); err != nil {
		t.Fatal(err)
	}

	_, err = client.CompanyMultiSource.CollectByID(context.Background(), 2, nil)

	transportError, ok := errors.AsType[*TransportError](err)
	if !ok || transportError.Attempts != 1 || drops.Load() != 1 {
		t.Fatalf("got %v, the API got the request %d times, want it once and no retry", err, drops.Load())
	}
}

func TestPrintingAClientNeverShowsTheAPIKey(t *testing.T) {
	client, _ := scriptedClient(t, nil)

	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		for _, value := range []any{client, *client} {
			if text := fmt.Sprintf(format, value); strings.Contains(text, testKey) ||
				strings.Contains(text, fmt.Sprintf("%x", testKey)) || !strings.Contains(text, "api.example.com") {
				t.Fatalf("%s gives %s", format, text)
			}
		}
	}
}

func TestPrintingAnEndpointGroupNeverShowsTheAPIKey(t *testing.T) {
	client, _ := scriptedClient(t, nil)
	groups := []any{client.CompanyMultiSource, *client.CompanyMultiSource, client.EmployeeMultiSource,
		*client.EmployeeMultiSource, client.JobMultiSource, *client.JobMultiSource, client.CompanyPost,
		*client.CompanyPost, client.EmployeePost, *client.EmployeePost, client.DataRequests, *client.DataRequests,
		client.AgenticSearch, *client.AgenticSearch}

	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q", "%t", "%x", "%d"} {
		for _, group := range groups {
			if text := fmt.Sprintf(format, group); strings.Contains(text, testKey) ||
				strings.Contains(text, fmt.Sprintf("%x", testKey)) {
				t.Fatalf("%s of %T gives %s", format, group, text)
			}
		}
	}
}

func TestPrintingAValueThatHoldsAClientNeverShowsTheAPIKey(t *testing.T) {
	client, _ := scriptedClient(t, nil)
	type service struct{ client *Client }
	type copied struct{ client Client }
	type grouped struct {
		companies *CompanyMultiSource
		requests  DataRequests
	}
	holders := []any{service{client}, &service{client}, copied{*client}, &copied{*client},
		grouped{client.CompanyMultiSource, *client.DataRequests}, []any{client, *client},
		map[string]any{"client": *client}, []service{{client}}, struct{ Client Client }{*client}}

	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q", "%t", "%x", "%d"} {
		for _, holder := range holders {
			if text := fmt.Sprintf(format, holder); strings.Contains(text, testKey) ||
				strings.Contains(text, fmt.Sprintf("%x", testKey)) {
				t.Fatalf("%s of %T gives %s", format, holder, text)
			}
		}
	}
}

func TestAConnectionNotMadeInTimeIsRetried(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			stall(false),
			status(http.StatusOK, nil, `{"id": 1}`),
		}, WithTimeout(5*time.Second))
		start := time.Now()

		response, err := collectOne(client)

		if err != nil || response.Attempts != 2 || time.Since(start) != 5500*time.Millisecond {
			t.Fatalf("got %v after %v, want a retry 0.5 seconds after the 5-second timeout", err, time.Since(start))
		}
	})
}

func TestNoAnswerAfterConnectingIsNotRetried(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			stall(true),
			status(http.StatusOK, nil, `{"id": 1}`),
		})
		start := time.Now()

		_, err := collectOne(client, WithTimeout(5*time.Second))

		transportError, ok := errors.AsType[*TransportError](err)
		if !ok || len(transport.requests) != 1 || time.Since(start) != 5*time.Second ||
			!strings.Contains(transportError.Message, "no answer from the API within 5s") ||
			!errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %v after %v, want no answer within 5s and no retry", err, time.Since(start))
		}
	})
}

type slowBody struct {
	ctx    context.Context
	chunks []string
	pause  time.Duration
}

func (b *slowBody) Read(buffer []byte) (int, error) {
	if len(b.chunks) == 0 {
		return 0, io.EOF
	}
	select {
	case <-b.ctx.Done():
		return 0, context.Cause(b.ctx)
	case <-time.After(b.pause):
	}
	read := copy(buffer, b.chunks[0])
	b.chunks = b.chunks[1:]
	return read, nil
}

func (b *slowBody) Close() error { return nil }

func slowReply(pause time.Duration) func(*http.Request) (*http.Response, error) {
	return func(request *http.Request) (*http.Response, error) {
		response := fakeResponse(request, http.StatusOK, nil, "")
		response.Body = &slowBody{ctx: request.Context(), chunks: []string{`{"id"`, `: 1}`}, pause: pause}
		return response, nil
	}
}

func TestTheTimeoutRestartsWithEachPartOfTheBody(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){slowReply(4 * time.Second)},
			WithTimeout(5*time.Second))

		response, err := collectOne(client)

		if err != nil || response.Data.ID == nil || *response.Data.ID != 1 {
			t.Fatalf("got %v, %v, want the record read in parts 4 seconds apart", response, err)
		}
	})
}

func TestABodyThatStallsIsATransportError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){slowReply(6 * time.Second)},
			WithTimeout(5*time.Second))

		_, err := collectOne(client)

		transportError, ok := errors.AsType[*TransportError](err)
		if !ok || !strings.Contains(transportError.Message, "no answer from the API within 5s") ||
			!errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %v, want no answer within 5s", err)
		}
	})
}

func TestACanceledContextStopsTheWaitBeforeARetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusTooManyRequests, http.Header{"Retry-After": {"30"}}, ""),
			status(http.StatusOK, nil, `{"id": 1}`),
		})
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		start := time.Now()

		_, err := client.CompanyMultiSource.CollectByID(ctx, 1, nil)

		if _, ok := errors.AsType[*TransportError](err); !ok || !errors.Is(err, context.DeadlineExceeded) ||
			len(transport.requests) != 1 || time.Since(start) != 10*time.Second {
			t.Fatalf("got %v after %v, want the deadline after 10 seconds", err, time.Since(start))
		}
	})
}

func TestWaitStopsWithTheContextErrorWhichAlsoMatchesItsCause(t *testing.T) {
	noCredits := &PaymentRequiredError{APIError{StatusCode: http.StatusPaymentRequired, Message: "no credits"}}
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(noCredits)

	for _, delay := range []time.Duration{0, -time.Second, time.Hour} {
		err := wait(ctx, delay)
		if _, status := errors.AsType[*APIError](err); status || !errors.Is(err, context.Canceled) ||
			!errors.Is(err, noCredits) {
			t.Fatalf("wait(%v) = %v, want the context's error, which matches its cause and is no status error",
				delay, err)
		}
	}
	if err := wait(context.Background(), 0); err != nil {
		t.Fatalf("wait(0) = %v on a live context", err)
	}
}

func TestARequestStoppedByAContextWithACauseReadsAsTheContextErrorAndAsItsCause(t *testing.T) {
	shutdown := errors.New("shutting down")
	noCredits := &PaymentRequiredError{APIError{StatusCode: http.StatusPaymentRequired, Message: "no credits"}}
	stops := map[string]func(cause error) (context.Context, error){
		"canceled before the request": func(cause error) (context.Context, error) {
			ctx, cancel := context.WithCancelCause(context.Background())
			cancel(cause)
			return ctx, context.Canceled
		},
		"canceled during the request": func(cause error) (context.Context, error) {
			ctx, cancel := context.WithCancelCause(context.Background())
			time.AfterFunc(time.Second, func() { cancel(cause) })
			return ctx, context.Canceled
		},
		"out of time during the request": func(cause error) (context.Context, error) {
			ctx, cancel := context.WithTimeoutCause(context.Background(), time.Second, cause)
			t.Cleanup(cancel)
			return ctx, context.DeadlineExceeded
		},
	}

	for name, stop := range stops {
		for _, cause := range []error{shutdown, noCredits} {
			synctest.Test(t, func(t *testing.T) {
				client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){stall(true)},
					WithMaxRetries(0))
				ctx, contextError := stop(cause)

				_, err := client.CompanyMultiSource.CollectByID(ctx, 1, nil)

				_, isTransport := errors.AsType[*TransportError](err)
				_, isStatus := errors.AsType[*APIError](err)
				if !isTransport || isStatus || !errors.Is(err, contextError) || !errors.Is(err, cause) {
					t.Fatalf("%s with the cause %v: got %v, want a transport error that is %v and the cause", name,
						cause, err, contextError)
				}
			})
		}
	}
}

type listError []string

func (e listError) Error() string { return strings.Join(e, ", ") }

func TestARequestStoppedByACauseDoesNotReadAsWhatTheCauseWraps(t *testing.T) {
	timedOut := &TransportError{Message: "no answer", Err: fmt.Errorf("no answer in time: %w", context.DeadlineExceeded)}
	causes := []error{timedOut, listError{"shutting down"}}

	for _, cause := range causes {
		client, transport := scriptedClient(t, nil)
		ctx, cancel := context.WithCancelCause(context.Background())
		cancel(cause)

		_, err := client.CompanyMultiSource.CollectByID(ctx, 1, nil)

		if !errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
			errors.Is(err, listError{"shutting down"}) || len(transport.requests) != 0 {
			t.Fatalf("with the cause %v: got %v after %d requests, want a canceled request and nothing else", cause,
				err, len(transport.requests))
		}
	}
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(timedOut)
	if err := stopped(ctx, nil); !errors.Is(err, timedOut) {
		t.Fatalf("got %v, want it to match the cause itself", err)
	}
}

type idleTransport struct {
	closed int
}

func (t *idleTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return fakeResponse(request, http.StatusOK, nil, `{"id": 1}`), nil
}

func (t *idleTransport) CloseIdleConnections() {
	t.closed++
}

func TestCloseIdleConnectionsReachesTheTransport(t *testing.T) {
	transport := &idleTransport{}
	client, err := NewClient(WithAPIKey(testKey), WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil {
		t.Fatal(err)
	}

	client.CloseIdleConnections()

	if _, err := collectOne(client); err != nil || transport.closed != 1 {
		t.Fatalf("closed %d times, then %v", transport.closed, err)
	}
}

func TestACanceledContextSendsNoRequest(t *testing.T) {
	client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, `{"id": 1}`),
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.CompanyMultiSource.CollectByID(ctx, 1, nil)

	if !errors.Is(err, context.Canceled) || len(transport.requests) != 0 {
		t.Fatalf("got %v after %d requests, want the canceled context at once", err, len(transport.requests))
	}
}

func TestANilContextIsRefused(t *testing.T) {
	client, transport := scriptedClient(t, nil)
	var ctx context.Context

	_, err := client.CompanyMultiSource.CollectByID(ctx, 1, nil)

	if !errors.Is(err, ErrInvalidArgument) || len(transport.requests) != 0 {
		t.Fatalf("got %v, want an invalid argument before any request", err)
	}
}

func TestOptionsOnACallWinOverTheClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusServiceUnavailable, nil, ""),
			status(http.StatusOK, nil, `{"id": 1}`),
		}, WithMaxRetries(0))

		response, err := collectOne(client, WithMaxRetries(1))

		if err != nil || response.Attempts != 2 {
			t.Fatalf("got %v, want the call's retry", err)
		}
	})
}

func TestOptionsOnACallOutOfRangeAreRefusedBeforeAnyRequest(t *testing.T) {
	for _, option := range []RequestOption{WithMaxRetries(-1), WithTimeout(0)} {
		client, transport := scriptedClient(t, nil)

		_, err := collectOne(client, option, nil)

		if !errors.Is(err, ErrInvalidArgument) || len(transport.requests) != 0 {
			t.Fatalf("got %v, want an invalid argument before any request", err)
		}
	}
}

func TestASuccessKeepsTheBodyAndTheFactsOfItsHeaders(t *testing.T) {
	body := `{"id": 1, "company_name": "Example Inc"}`
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, http.Header{
			"X-Credits-Remaining": {"990"},
			"X-Credits-Charged":   {"1"},
			"X-Total-Results":     {"2500"},
			"X-Total-Pages":       {"3"},
			"X-Next-Page-After":   {"cursor-1"},
			"X-Snapshot-Token":    {"snapshot-1"},
			"X-Correlation-Id":    {"correlation-1"},
			"X-Example-Header":    {"Example value"},
		}, body),
	})

	response, err := collectOne(client)

	if err != nil {
		t.Fatal(err)
	}
	if response.Data.CompanyName == nil || *response.Data.CompanyName != "Example Inc" || string(response.Body) != body ||
		response.StatusCode != http.StatusOK || response.Attempts != 1 ||
		response.Header.Get("x-example-header") != "Example value" {
		t.Fatalf("got %+v", response)
	}
	if *response.CreditsRemaining != 990 || *response.CreditsCharged != 1 || *response.TotalResults != 2500 ||
		*response.TotalPages != 3 || *response.NextPageAfter != "cursor-1" || *response.SnapshotToken != "snapshot-1" ||
		deref(response.CorrelationID) != "correlation-1" {
		t.Fatalf("got the header facts %+v", response)
	}
}

func TestHeadersTheAPIDidNotSendGiveNil(t *testing.T) {
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, `{"id": 1}`),
	})

	response, err := collectOne(client)

	if err != nil {
		t.Fatal(err)
	}
	if response.CreditsRemaining != nil || response.CreditsCharged != nil || response.TotalResults != nil ||
		response.TotalPages != nil || response.NextPageAfter != nil || response.SnapshotToken != nil ||
		response.CorrelationID != nil {
		t.Fatalf("got %+v, want nil for every header fact", response)
	}
}

func TestABodyThatIsNotJSONIsATransportError(t *testing.T) {
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, "<html>Example</html>"),
	})

	response, err := collectOne(client)

	if transportError, ok := errors.AsType[*TransportError](err); !ok || response != nil || transportError.Attempts != 1 {
		t.Fatalf("got %v, %v, want a transport error", response, err)
	}
}

func TestEachErrorStatusGivesItsError(t *testing.T) {
	cases := []struct {
		code  int
		match func(error) bool
	}{
		{400, isType[*RequestValidationError]},
		{422, isType[*RequestValidationError]},
		{401, isType[*AuthenticationError]},
		{403, isType[*AuthenticationError]},
		{402, isType[*PaymentRequiredError]},
		{404, isType[*NotFoundError]},
		{429, isType[*RateLimitError]},
		{500, isType[*ServerError]},
		{503, isType[*ServerError]},
		{599, isType[*ServerError]},
		{409, isExactlyAPIError},
		{302, isExactlyAPIError},
	}
	for _, test := range cases {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(test.code, http.Header{"X-Correlation-Id": {"correlation-1"}}, `{"detail": "Example message"}`),
		}, WithMaxRetries(0))

		_, err := collectOne(client)

		apiError, ok := errors.AsType[*APIError](err)
		if !test.match(err) || !ok || apiError.StatusCode != test.code || apiError.Message != "Example message" ||
			deref(apiError.CorrelationID) != "correlation-1" {
			t.Fatalf("got %T %v for %d", err, err, test.code)
		}
	}
}

func isType[E error](err error) bool {
	_, ok := err.(E)
	return ok
}

func isExactlyAPIError(err error) bool {
	_, ok := err.(*APIError)
	return ok
}

const wantCreditsHint = "Discuss your credit needs with your account manager or explore available plans in the " +
	"self-service platform."

func TestAnErrorKeepsTheFactsOfTheResponse(t *testing.T) {
	body := `{"detail": "Insufficient credits"}`
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusPaymentRequired, http.Header{
			"X-Credits-Remaining": {"0"},
			"Retry-After":         {"5"},
			"X-Correlation-Id":    {"correlation-1"},
		}, body),
	})

	_, err := collectOne(client)

	payment, ok := errors.AsType[*PaymentRequiredError](err)
	if !ok || payment.Message != "Insufficient credits" || string(payment.Body) != body ||
		payment.Header.Get("x-credits-remaining") != "0" || payment.Attempts != 1 ||
		*payment.RetryAfter != 5*time.Second || payment.Hint != wantCreditsHint ||
		deref(payment.CorrelationID) != "correlation-1" ||
		payment.Error() != "coresignal: 402 Insufficient credits. Hint: "+wantCreditsHint {
		t.Fatalf("got %#v", err)
	}
}

func TestAnErrorWithoutACorrelationIDHeaderHasNone(t *testing.T) {
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusUnauthorized, nil, `{"message": "Example message"}`),
	})

	_, err := collectOne(client)

	if apiError, ok := errors.AsType[*APIError](err); !ok || apiError.CorrelationID != nil {
		t.Fatalf("got %#v, want an API error without a correlation ID", err)
	}
}

func TestABulkCollectShortOfCreditsHintsToCollectFewerRecords(t *testing.T) {
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusPaymentRequired, nil, `{"detail": "Not enough credits"}`),
	})

	_, err := client.DataRequests.Files(context.Background(), "433869ec-0a98-4dcd-9b13-db4df58260f5")

	payment, ok := errors.AsType[*PaymentRequiredError](err)
	want := "Collect fewer records, with Limit or fewer IDs, or discuss your credit needs with your account manager or " +
		"explore available plans in the self-service platform."
	if !ok || payment.Hint != want {
		t.Fatalf("got %#v", err)
	}
}

func TestAnErrorNeverShowsTheAPIKey(t *testing.T) {
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusUnauthorized, nil, `{"detail": "The key test-key is not valid"}`),
	})

	_, err := collectOne(client)

	authentication, ok := errors.AsType[*AuthenticationError](err)
	if !ok || strings.Contains(err.Error(), testKey) || authentication.Message != "The key test-key is not valid" {
		t.Fatalf("got %q with the message %q", err, authentication.Message)
	}
}
