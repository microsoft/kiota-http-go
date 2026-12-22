package nethttplibrary

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	assert "github.com/stretchr/testify/assert"
)

type TestMiddleware struct{}

func (middleware TestMiddleware) Intercept(pipeline Pipeline, middlewareIndex int, req *http.Request) (*http.Response, error) {
	req.Header.Add("test", "test-header")

	return pipeline.Next(req, middlewareIndex)
}

func TestCanInterceptRequests(t *testing.T) {
	transport := NewCustomTransport(&TestMiddleware{})
	client := &http.Client{Transport: transport}
	resp, _ := client.Get("https://example.com")

	expect := "test-header"
	got := resp.Request.Header.Get("test")

	if expect != got {
		t.Errorf("Expected: %v, but received: %v", expect, got)
	}
}

func TestCanInterceptMultipleRequests(t *testing.T) {
	transport := NewCustomTransport(&TestMiddleware{})
	client := &http.Client{Transport: transport}
	resp, _ := client.Get("https://example.com")

	expect := "test-header"
	got := resp.Request.Header.Get("test")

	if expect != got {
		t.Errorf("Expected: %v, but received: %v", expect, got)
	}

	resp2, _ := client.Get("https://example.com")

	got2 := resp2.Request.Header.Get("test")

	if expect != got2 {
		t.Errorf("Expected: %v, but received: %v", expect, got2)
	}
}

func TestItReturnsADefaultTransport(t *testing.T) {
	transport := GetDefaultTransport()
	assert.NotNil(t, transport)
	defaultTransport, ok := transport.(*http.Transport)
	assert.True(t, ok)
	assert.True(t, defaultTransport.ForceAttemptHTTP2)
}

func TestItAcceptsACustomizedTransport(t *testing.T) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ForceAttemptHTTP2 = false
	customTransport := NewCustomTransportWithParentTransport(transport)
	assert.NotNil(t, customTransport)
	result, ok := customTransport.middlewarePipeline.transport.(*http.Transport)
	assert.True(t, ok)
	assert.False(t, result.ForceAttemptHTTP2)
}

func TestItGetsADefaultTransportIfNoneIsProvided(t *testing.T) {
	customTransport := NewCustomTransport()
	assert.NotNil(t, customTransport.middlewarePipeline.transport)
}

type dynamicPipeline struct {
	next func(req *http.Request, middlewareIndex int) (*http.Response, error)
}

func (d *dynamicPipeline) Next(req *http.Request, middlewareIndex int) (*http.Response, error) {
	if d.next != nil {
		return d.next(req, middlewareIndex)
	}
	return nil, nil
}

type trackingReadCloser struct {
	io.Reader
	closed bool
}

func (t *trackingReadCloser) Close() error {
	t.closed = true
	return nil
}


func TestPipelineNilSafetyAndTypedNilObservability(t *testing.T) {
	var nilTransport *customTransport
	resp, err := nilTransport.RoundTrip(&http.Request{})
	assert.Nil(t, resp)
	assert.Error(t, err)

	var nilPipeline *middlewarePipeline
	resp, err = nilPipeline.Next(&http.Request{}, 0)
	assert.Nil(t, resp)
	assert.Error(t, err)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	var nilMiddleware *ChaosHandler
	transport := NewCustomTransport(nil, nilMiddleware, &TestMiddleware{})

	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	assert.NoError(t, err)
	var nilObs *ObservabilityOptions
	req = req.WithContext(context.WithValue(req.Context(), observabilityOptionsKeyValue, nilObs))

	resp, err = transport.RoundTrip(req)
	assert.NoError(t, err)
	if assert.NotNil(t, resp) {
		_ = resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "test-header", resp.Request.Header.Get("test"))
	}

	nilReqResp, err := transport.RoundTrip(nil)
	assert.Nil(t, nilReqResp)
	assert.Error(t, err)

	noRoundTripper := newMiddlewarePipeline(nil, nil)
	resp, err = noRoundTripper.Next(req, 0)
	assert.Nil(t, resp)
	assert.Error(t, err)

	var typedNilRoundTripper *http.Transport
	typedNilPipeline := newMiddlewarePipeline(nil, typedNilRoundTripper)
	resp, err = typedNilPipeline.Next(req, 0)
	assert.Nil(t, resp)
	assert.Error(t, err)

	customWithTypedNilParent := NewCustomTransportWithParentTransport(typedNilRoundTripper, &TestMiddleware{})
	assert.NotNil(t, customWithTypedNilParent.middlewarePipeline.transport)
}
