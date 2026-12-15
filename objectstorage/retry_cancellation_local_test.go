// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Local HTTP fixture for the SDK retry cancellation change. No OCI resources
// or real credentials are used. The generated client and HTTP stack are real.
package objectstorage_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/oci-go-sdk/v65/objectstorage"
)

// Count entry into the real HTTP client, including attempts with canceled
// contexts that net/http rejects before they reach the loopback server.
type localRetryDispatcher struct {
	client   *http.Client
	endpoint *url.URL
	attempts atomic.Int32
	calls    chan struct{}
}

func (d *localRetryDispatcher) Do(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != d.endpoint.Scheme || req.URL.Host != d.endpoint.Host || req.Method != http.MethodGet || req.URL.Path != "/n" {
		return nil, fmt.Errorf("local fixture rejected unexpected destination or operation: %s %s", req.Method, req.URL)
	}
	d.attempts.Add(1)
	d.calls <- struct{}{}
	return d.client.Do(req)
}

func localRetryClient(t *testing.T, handler http.HandlerFunc) (objectstorage.ObjectStorageClient, *localRetryDispatcher) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoint, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	config := common.NewRawConfigurationProvider("local-tenancy", "local-user", "us-phoenix-1", "local-fingerprint", string(keyPEM), nil)
	client, err := objectstorage.NewObjectStorageClientWithConfigurationProvider(config)
	if err != nil {
		t.Fatal(err)
	}
	transport := &http.Transport{Proxy: nil}
	t.Cleanup(transport.CloseIdleConnections)
	dispatcher := &localRetryDispatcher{
		client: &http.Client{
			Transport: transport,
			Timeout:   2 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return errors.New("local fixture forbids redirects")
			},
		},
		endpoint: endpoint,
		calls:    make(chan struct{}, 32),
	}
	client.Host = server.URL
	client.HTTPClient = dispatcher
	client.Configuration.CircuitBreaker = nil
	return client, dispatcher
}

func localRetryPolicy(attempts uint, next func(common.OCIOperationResponse) time.Duration) common.RetryPolicy {
	return common.NewRetryPolicy(attempts, common.DefaultShouldRetryOperation, next)
}

func localNamespaceRequest(policy *common.RetryPolicy) objectstorage.GetNamespaceRequest {
	return objectstorage.GetNamespaceRequest{RequestMetadata: common.RequestMetadata{RetryPolicy: policy}}
}

func localThrottle(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("opc-request-id", "local-throttle")
	w.WriteHeader(http.StatusTooManyRequests)
	_, _ = w.Write([]byte(`{"code":"TooManyRequests","message":"local fixture is busy"}`))
}

func TestLocalServiceClientRetrySuccess(t *testing.T) {
	var requests atomic.Int32
	client, dispatcher := localRetryClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			t.Error("generated client did not sign its request")
		}
		if requests.Add(1) == 1 {
			localThrottle(w)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`"local-namespace"`))
	})
	policy := localRetryPolicy(3, func(common.OCIOperationResponse) time.Duration { return time.Millisecond })
	response, err := client.GetNamespace(context.Background(), localNamespaceRequest(&policy))
	if err != nil || response.Value == nil || *response.Value != "local-namespace" {
		t.Fatalf("namespace after retry: response=%v err=%v", response, err)
	}
	if got := dispatcher.attempts.Load(); got != 2 {
		t.Fatalf("attempts=%d, want 2", got)
	}
}

func TestLocalServiceClientRetryExhaustion(t *testing.T) {
	client, dispatcher := localRetryClient(t, func(w http.ResponseWriter, _ *http.Request) { localThrottle(w) })
	policy := localRetryPolicy(3, func(common.OCIOperationResponse) time.Duration { return time.Millisecond })
	response, err := client.GetNamespace(context.Background(), localNamespaceRequest(&policy))
	if serviceErr, ok := common.IsServiceError(err); !ok || serviceErr.GetHTTPStatusCode() != http.StatusTooManyRequests {
		t.Fatalf("want final 429 service error, got %v", err)
	}
	if response.RawResponse == nil || response.RawResponse.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("lost last completed HTTP response: %v", response)
	}
	if got := dispatcher.attempts.Load(); got != 3 {
		t.Fatalf("attempts=%d, want 3", got)
	}
}

func TestLocalServiceClientRetryCanceledBeforeCall(t *testing.T) {
	client, dispatcher := localRetryClient(t, func(w http.ResponseWriter, _ *http.Request) { localThrottle(w) })
	policy := localRetryPolicy(3, func(common.OCIOperationResponse) time.Duration { return time.Millisecond })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.GetNamespace(ctx, localNamespaceRequest(&policy))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	select {
	case <-dispatcher.calls:
		t.Fatal("canceled call started an HTTP attempt")
	case <-time.After(300 * time.Millisecond):
	}
}

func TestLocalServiceClientRetryCanceledDuringBackoff(t *testing.T) {
	client, dispatcher := localRetryClient(t, func(w http.ResponseWriter, _ *http.Request) { localThrottle(w) })
	backoffStarted := make(chan struct{})
	allowBackoff := make(chan struct{})
	var release sync.Once
	releaseBackoff := func() { release.Do(func() { close(allowBackoff) }) }
	defer releaseBackoff()
	var notify sync.Once
	policy := localRetryPolicy(3, func(common.OCIOperationResponse) time.Duration {
		notify.Do(func() { close(backoffStarted) })
		// Do not let the retry timer start until the test has canceled.
		// Scheduler delays must not permit a valid retry before cancellation.
		<-allowBackoff
		return 200 * time.Millisecond
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type result struct {
		response objectstorage.GetNamespaceResponse
		err      error
	}
	done := make(chan result, 1)
	go func() {
		response, err := client.GetNamespace(ctx, localNamespaceRequest(&policy))
		done <- result{response, err}
	}()
	select {
	case <-backoffStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("did not reach retry backoff")
	}
	<-dispatcher.calls // first completed 429
	cancel()
	releaseBackoff()
	select {
	case got := <-done:
		if !errors.Is(got.err, context.Canceled) {
			t.Fatalf("want context.Canceled, got %v", got.err)
		}
		if got.response.RawResponse == nil || got.response.RawResponse.StatusCode != http.StatusTooManyRequests {
			t.Fatalf("cancellation lost the completed 429 response: %v", got.response)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancellation did not return")
	}
	select {
	case <-dispatcher.calls:
		t.Fatal("retry started another HTTP attempt after cancellation")
	case <-time.After(400 * time.Millisecond):
	}
}

func TestLocalServiceClientRetryCanceledInFlight(t *testing.T) {
	started := make(chan struct{})
	serverCanceled := make(chan struct{})
	var requests atomic.Int32
	client, dispatcher := localRetryClient(t, func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			localThrottle(w)
			return
		}
		close(started)
		<-r.Context().Done()
		close(serverCanceled)
	})
	policy := localRetryPolicy(3, func(common.OCIOperationResponse) time.Duration { return time.Millisecond })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type result struct {
		response objectstorage.GetNamespaceResponse
		err      error
	}
	done := make(chan result, 1)
	go func() {
		response, err := client.GetNamespace(ctx, localNamespaceRequest(&policy))
		done <- result{response, err}
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("second request did not reach the local server")
	}
	cancel()
	select {
	case got := <-done:
		if !errors.Is(got.err, context.Canceled) {
			t.Fatalf("want context.Canceled, got %v", got.err)
		}
		if got.response.RawResponse == nil || got.response.RawResponse.StatusCode != http.StatusTooManyRequests {
			t.Fatalf("in-flight cancellation lost the first attempt’s 429 response: %v", got.response)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("in-flight cancellation did not return")
	}
	select {
	case <-serverCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("cancellation did not reach the real HTTP transport")
	}
	if got := dispatcher.attempts.Load(); got != 2 {
		t.Fatalf("attempts=%d, want 2", got)
	}
}
