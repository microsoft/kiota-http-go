package nethttplibrary

import (
	"context"
	"errors"
	"io"
	nethttp "net/http"
	httptest "net/http/httptest"
	"net/url"
	"strings"
	testing "testing"

	"strconv"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

func TestItCreatesANewRedirectHandler(t *testing.T) {
	handler := NewRedirectHandler()
	if handler == nil {
		t.Error("handler is nil")
	}
}

func TestItDoesntRedirectWithoutMiddleware(t *testing.T) {
	requestCount := int64(0)
	testServer := httptest.NewServer(nethttp.HandlerFunc(func(res nethttp.ResponseWriter, req *nethttp.Request) {
		requestCount++
		res.Header().Set("Location", "/"+strconv.FormatInt(requestCount, 10))
		res.WriteHeader(301)
		res.Write([]byte("body"))
	}))
	defer func() { testServer.Close() }()
	req, err := nethttp.NewRequest(nethttp.MethodGet, testServer.URL, nil)
	if err != nil {
		t.Error(err)
	}
	client := getDefaultClientWithoutMiddleware()
	resp, err := client.Do(req)
	if err != nil {
		t.Error(err)
	}
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), requestCount)
}

func TestItHonoursShouldRedirect(t *testing.T) {
	requestCount := int64(0)
	testServer := httptest.NewServer(nethttp.HandlerFunc(func(res nethttp.ResponseWriter, req *nethttp.Request) {
		requestCount++
		res.Header().Set("Location", "/"+strconv.FormatInt(requestCount, 10))
		res.WriteHeader(301)
		res.Write([]byte("body"))
	}))
	defer func() { testServer.Close() }()
	handler := NewRedirectHandlerWithOptions(RedirectHandlerOptions{
		ShouldRedirect: func(req *nethttp.Request, res *nethttp.Response) bool {
			return false
		},
	})
	req, err := nethttp.NewRequest(nethttp.MethodGet, testServer.URL, nil)
	if err != nil {
		t.Error(err)
	}
	resp, err := handler.Intercept(newNoopPipeline(), 0, req)
	if err != nil {
		t.Error(err)
	}
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), requestCount)
}

func TestItHonoursMaxRedirect(t *testing.T) {
	requestCount := int64(0)
	testServer := httptest.NewServer(nethttp.HandlerFunc(func(res nethttp.ResponseWriter, req *nethttp.Request) {
		requestCount++
		res.Header().Set("Location", "/"+strconv.FormatInt(requestCount, 10))
		res.WriteHeader(301)
		res.Write([]byte("body"))
	}))
	defer func() { testServer.Close() }()
	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodGet, testServer.URL, nil)
	if err != nil {
		t.Error(err)
	}
	resp, err := handler.Intercept(newNoopPipeline(), 0, req)
	if err != nil {
		t.Error(err)
	}
	assert.NotNil(t, resp)
	assert.Equal(t, int64(defaultMaxRedirects+1), requestCount)
}

func TestItStripsAuthorizationHeaderOnDifferentHost(t *testing.T) {
	testServer := httptest.NewServer(nethttp.HandlerFunc(func(res nethttp.ResponseWriter, req *nethttp.Request) {
		res.Header().Set("Location", "https://www.bing.com/")
		res.WriteHeader(301)
		res.Write([]byte("body"))
	}))
	defer func() { testServer.Close() }()
	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodGet, testServer.URL, nil)
	if err != nil {
		t.Error(err)
	}
	req.Header.Set("Authorization", "Bearer 12345")
	client := getDefaultClientWithoutMiddleware()
	resp, err := client.Do(req)
	if err != nil {
		t.Error(err)
	}
	result, err := handler.getRedirectRequest(req, resp)
	if err != nil {
		t.Error(err)
	}
	assert.NotNil(t, result)
	assert.Equal(t, "www.bing.com", result.Host)
	assert.Equal(t, "", result.Header.Get("Authorization"))
}

func TestItStripsSensitiveHeadersOnCrossHostRedirect(t *testing.T) {
	testServer := httptest.NewServer(nethttp.HandlerFunc(func(res nethttp.ResponseWriter, req *nethttp.Request) {
		res.Header().Set("Location", "https://other.example.com/api")
		res.WriteHeader(301)
		res.Write([]byte("body"))
	}))
	defer func() { testServer.Close() }()

	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodGet, testServer.URL, nil)
	if err != nil {
		t.Error(err)
	}
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("Cookie", "session=SECRET")

	client := getDefaultClientWithoutMiddleware()
	resp, err := client.Do(req)
	if err != nil {
		t.Error(err)
	}

	result, err := handler.getRedirectRequest(req, resp)
	if err != nil {
		t.Error(err)
	}

	assert.NotNil(t, result)
	assert.Equal(t, "", result.Header.Get("Authorization"))
	assert.Equal(t, "", result.Header.Get("Cookie"))
}

func TestItStripsSensitiveHeadersOnSchemeChange(t *testing.T) {
	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/v1/api", nil)
	if err != nil {
		t.Error(err)
	}
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("Cookie", "session=SECRET")

	resp := &nethttp.Response{
		StatusCode: 301,
		Header:     nethttp.Header{},
	}
	resp.Header.Set("Location", "http://example.com/v1/api")

	result, err := handler.getRedirectRequest(req, resp)
	if err != nil {
		t.Error(err)
	}

	assert.NotNil(t, result)
	assert.Equal(t, "", result.Header.Get("Authorization"))
	assert.Equal(t, "", result.Header.Get("Cookie"))
}

func TestItKeepsSensitiveHeadersOnSameHostAndScheme(t *testing.T) {
	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/v1/api", nil)
	if err != nil {
		t.Error(err)
	}
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("Cookie", "session=SECRET")
	req.Header.Set("Content-Type", "application/json")

	resp := &nethttp.Response{
		StatusCode: 301,
		Header:     nethttp.Header{},
	}
	resp.Header.Set("Location", "https://example.com/v2/api")

	result, err := handler.getRedirectRequest(req, resp)
	if err != nil {
		t.Error(err)
	}

	assert.NotNil(t, result)
	assert.Equal(t, "Bearer token", result.Header.Get("Authorization"))
	assert.Equal(t, "session=SECRET", result.Header.Get("Cookie"))
	assert.Equal(t, "application/json", result.Header.Get("Content-Type"))
}

func TestItUsesCustomScrubber(t *testing.T) {
	customScrubber := func(request *nethttp.Request, originalURL *url.URL) {
		// Custom logic: never remove headers
	}

	handler := NewRedirectHandlerWithOptions(RedirectHandlerOptions{
		MaxRedirects:          defaultMaxRedirects,
		ScrubSensitiveHeaders: customScrubber,
		ShouldRedirect: func(req *nethttp.Request, res *nethttp.Response) bool {
			return true
		},
	})

	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://graph.microsoft.com/v1.0/me", nil)
	if err != nil {
		t.Error(err)
	}
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("Cookie", "session=SECRET")

	resp := &nethttp.Response{
		StatusCode: 301,
		Header:     nethttp.Header{},
	}
	resp.Header.Set("Location", "https://evil.attacker.com/steal")

	result, err := handler.getRedirectRequest(req, resp)
	if err != nil {
		t.Error(err)
	}

	assert.NotNil(t, result)
	// Headers should be kept because custom scrubber doesn't remove them
	assert.Equal(t, "Bearer token", result.Header.Get("Authorization"))
	assert.Equal(t, "session=SECRET", result.Header.Get("Cookie"))
}

func TestItStripsSensitiveHeadersOnPortChange(t *testing.T) {
	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodGet, "http://example.org:8080/foo", nil)
	if err != nil {
		t.Error(err)
	}
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("Cookie", "session=SECRET")

	resp := &nethttp.Response{
		StatusCode: 301,
		Header:     nethttp.Header{},
	}
	resp.Header.Set("Location", "http://example.org:9090/bar")

	result, err := handler.getRedirectRequest(req, resp)
	if err != nil {
		t.Error(err)
	}

	assert.NotNil(t, result)
	assert.Equal(t, "example.org:9090", result.URL.Host)
	assert.Equal(t, "", result.Header.Get("Authorization"))
	assert.Equal(t, "", result.Header.Get("Cookie"))
}

func TestItKeepsSensitiveHeadersOnSamePort(t *testing.T) {
	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodGet, "http://example.org:8080/foo", nil)
	if err != nil {
		t.Error(err)
	}
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("Cookie", "session=SECRET")
	req.Header.Set("Content-Type", "application/json")

	resp := &nethttp.Response{
		StatusCode: 302,
		Header:     nethttp.Header{},
	}
	resp.Header.Set("Location", "http://example.org:8080/bar")

	result, err := handler.getRedirectRequest(req, resp)
	if err != nil {
		t.Error(err)
	}

	assert.NotNil(t, result)
	assert.Equal(t, "example.org:8080", result.URL.Host)
	assert.Equal(t, "Bearer token", result.Header.Get("Authorization"))
	assert.Equal(t, "session=SECRET", result.Header.Get("Cookie"))
	assert.Equal(t, "application/json", result.Header.Get("Content-Type"))
}

func TestDefaultScrubberHandlesNilGracefully(t *testing.T) {
	// Should not panic with nil values
	assert.NotPanics(t, func() {
		DefaultScrubSensitiveHeaders(nil, nil)
	})

	req, _ := nethttp.NewRequest(nethttp.MethodGet, "https://example.com", nil)
	assert.NotPanics(t, func() {
		DefaultScrubSensitiveHeaders(req, nil)
	})
}

func TestItKeepsHeadersOnRelativeUrlRedirect(t *testing.T) {
	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/v1/api", nil)
	if err != nil {
		t.Error(err)
	}
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("Cookie", "session=SECRET")

	resp := &nethttp.Response{
		StatusCode: 307,
		Header:     nethttp.Header{},
	}
	resp.Header.Set("Location", "/v2/api")

	result, err := handler.getRedirectRequest(req, resp)
	if err != nil {
		t.Error(err)
	}

	assert.NotNil(t, result)
	assert.Equal(t, "Bearer token", result.Header.Get("Authorization"))
	assert.Equal(t, "session=SECRET", result.Header.Get("Cookie"))
	assert.Equal(t, "https://example.com/v2/api", result.URL.String())
}

func TestRedirectMethodAndBodySemantics(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		method         string
		expectedMethod string
		expectBody     bool
	}{
		{name: "301 POST becomes GET", statusCode: movedPermanently, method: nethttp.MethodPost, expectedMethod: nethttp.MethodGet},
		{name: "302 POST becomes GET", statusCode: found, method: nethttp.MethodPost, expectedMethod: nethttp.MethodGet},
		{name: "303 PUT becomes GET", statusCode: seeOther, method: nethttp.MethodPut, expectedMethod: nethttp.MethodGet},
		{name: "303 GET remains GET", statusCode: seeOther, method: nethttp.MethodGet, expectedMethod: nethttp.MethodGet},
		{name: "303 HEAD remains HEAD", statusCode: seeOther, method: nethttp.MethodHead, expectedMethod: nethttp.MethodHead},
		{name: "307 preserves POST and body", statusCode: temporaryRedirect, method: nethttp.MethodPost, expectedMethod: nethttp.MethodPost, expectBody: true},
		{name: "308 preserves POST and body", statusCode: permanentRedirect, method: nethttp.MethodPost, expectedMethod: nethttp.MethodPost, expectBody: true},
	}

	bodyHeaders := []string{
		"Content-Length",
		"Transfer-Encoding",
		"Content-Type",
		"Content-Encoding",
		"Content-Language",
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewRedirectHandler()
			req, err := nethttp.NewRequest(test.method, "https://example.com/source", strings.NewReader("request body"))
			assert.NoError(t, err)
			req.Header.Set("Content-Length", "12")
			req.Header.Set("Transfer-Encoding", "chunked")
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Content-Encoding", "gzip")
			req.Header.Set("Content-Language", "en-US")
			req.Header.Set("X-Custom", "preserved")
			req.TransferEncoding = []string{"chunked"}

			_, err = io.ReadAll(req.Body)
			assert.NoError(t, err)

			resp := &nethttp.Response{
				StatusCode: test.statusCode,
				Header:     nethttp.Header{"Location": []string{"https://example.com/target"}},
			}
			result, err := handler.getRedirectRequest(req, resp)
			assert.NoError(t, err)
			assert.Equal(t, test.expectedMethod, result.Method)
			assert.Equal(t, "preserved", result.Header.Get("X-Custom"))

			if test.expectBody {
				replayedBody, readErr := io.ReadAll(result.Body)
				assert.NoError(t, readErr)
				assert.Equal(t, "request body", string(replayedBody))
				assert.NotNil(t, result.GetBody)
				assert.Equal(t, req.ContentLength, result.ContentLength)
				assert.Equal(t, req.TransferEncoding, result.TransferEncoding)
				for _, header := range bodyHeaders {
					assert.Equal(t, req.Header.Get(header), result.Header.Get(header))
				}
			} else {
				assert.Nil(t, result.Body)
				assert.Nil(t, result.GetBody)
				assert.Zero(t, result.ContentLength)
				assert.Nil(t, result.TransferEncoding)
				assert.Nil(t, result.Trailer)
				for _, header := range bodyHeaders {
					assert.Empty(t, result.Header.Get(header))
				}
			}
		})
	}
}

func TestItDoesNotFollow307Or308WithUnreplayableBody(t *testing.T) {
	for _, statusCode := range []int{temporaryRedirect, permanentRedirect} {
		t.Run(strconv.Itoa(statusCode), func(t *testing.T) {
			requestCount := 0
			testServer := httptest.NewServer(nethttp.HandlerFunc(func(res nethttp.ResponseWriter, req *nethttp.Request) {
				requestCount++
				res.Header().Set("Location", "/redirected")
				res.WriteHeader(statusCode)
			}))
			defer testServer.Close()

			req, err := nethttp.NewRequest(nethttp.MethodPost, testServer.URL, io.NopCloser(strings.NewReader("request body")))
			assert.NoError(t, err)
			assert.Nil(t, req.GetBody)

			resp, err := NewRedirectHandler().Intercept(newNoopPipeline(), 0, req)
			assert.NoError(t, err)
			assert.Equal(t, statusCode, resp.StatusCode)
			assert.Equal(t, 1, requestCount)
		})
	}
}

func TestRedirectDropsBodyHeadersAndSensitiveHeadersAcrossOrigins(t *testing.T) {
	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodPost, "https://example.com/source", strings.NewReader("request body"))
	assert.NoError(t, err)
	req.Header.Set("Authorization", "******")
	req.Header.Set("Cookie", "session=SECRET")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")

	resp := &nethttp.Response{
		StatusCode: found,
		Header:     nethttp.Header{"Location": []string{"https://other.example.com/target"}},
	}
	result, err := handler.getRedirectRequest(req, resp)
	assert.NoError(t, err)
	assert.Equal(t, nethttp.MethodGet, result.Method)
	assert.Nil(t, result.Body)
	assert.Empty(t, result.Header.Get("Content-Type"))
	assert.Empty(t, result.Header.Get("Content-Encoding"))
	assert.Empty(t, result.Header.Get("Authorization"))
	assert.Empty(t, result.Header.Get("Cookie"))
}

func TestRedirectResolvesRelativeReferences(t *testing.T) {
	handler := NewRedirectHandler()

	testCases := []struct {
		name        string
		baseURL     string
		location    string
		expectedURL string
	}{
		{
			name:        "root relative",
			baseURL:     "https://example.com/api/v1/users",
			location:    "/v2/items",
			expectedURL: "https://example.com/v2/items",
		},
		{
			name:        "relative path without leading slash",
			baseURL:     "https://example.com/api/v1/users",
			location:    "details",
			expectedURL: "https://example.com/api/v1/details",
		},
		{
			name:        "dot slash relative path",
			baseURL:     "https://example.com/api/v1/users",
			location:    "./profile",
			expectedURL: "https://example.com/api/v1/profile",
		},
		{
			name:        "parent relative path",
			baseURL:     "https://example.com/api/v1/users",
			location:    "../auth",
			expectedURL: "https://example.com/api/auth",
		},
		{
			name:        "query string relative",
			baseURL:     "https://example.com/api/v1/users",
			location:    "?page=2",
			expectedURL: "https://example.com/api/v1/users?page=2",
		},
		{
			name:        "absolute url unchanged",
			baseURL:     "https://example.com/api/v1/users",
			location:    "https://other.example.com/callback",
			expectedURL: "https://other.example.com/callback",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := nethttp.NewRequest(nethttp.MethodGet, tc.baseURL, nil)
			assert.NoError(t, err)

			resp := &nethttp.Response{
				StatusCode: found,
				Header:     nethttp.Header{"Location": []string{tc.location}},
			}

			result, err := handler.getRedirectRequest(req, resp)
			assert.NoError(t, err)
			assert.Equal(t, tc.expectedURL, result.URL.String())
			assert.Equal(t, result.URL.Host, result.Host)
		})
	}
}

func TestRedirectMissingLocationReturnsError(t *testing.T) {
	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/test", nil)
	assert.NoError(t, err)

	resp := &nethttp.Response{
		StatusCode: found,
		Header:     nethttp.Header{},
	}
	result, err := handler.getRedirectRequest(req, resp)
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestRedirectHandlerNilRequest(t *testing.T) {
	handler := NewRedirectHandler()
	resp, err := handler.Intercept(nil, 0, nil)
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "req cannot be nil")
}

func TestRedirectHandlerOptionsNilSafety(t *testing.T) {
	var nilOpts *RedirectHandlerOptions
	assert.NotNil(t, nilOpts.GetShouldRedirect())
	assert.True(t, nilOpts.GetShouldRedirect()(nil, nil))
	assert.Equal(t, defaultMaxRedirects, nilOpts.GetMaxRedirect())
	assert.NotNil(t, nilOpts.GetScrubSensitiveHeaders())

	emptyOpts := &RedirectHandlerOptions{}
	assert.NotNil(t, emptyOpts.GetShouldRedirect())
	assert.True(t, emptyOpts.GetShouldRedirect()(nil, nil))
}

type redirectTracingPipeline struct {
	calls        int
	receivedReqs []*nethttp.Request
}

func (p *redirectTracingPipeline) Next(req *nethttp.Request, middlewareIndex int) (*nethttp.Response, error) {
	p.calls++
	p.receivedReqs = append(p.receivedReqs, req)
	if p.calls == 1 {
		return &nethttp.Response{
			StatusCode: 302,
			Header: nethttp.Header{
				"Location": []string{"https://example.com/redirected"},
			},
			Request: req,
		}, nil
	}
	return &nethttp.Response{
		StatusCode: 200,
		Header:     nethttp.Header{},
		Request:    req,
	}, nil
}

func TestRedirectHandler_SpanHierarchyAndContextNesting(t *testing.T) {
	tracerProvider := newRecordingTracerProvider()
	prevProvider := otel.GetTracerProvider()
	otel.SetTracerProvider(tracerProvider)
	defer otel.SetTracerProvider(prevProvider)

	handler := NewRedirectHandler()
	pipeline := &redirectTracingPipeline{}

	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/initial", nil)
	require.NoError(t, err)

	obsOptions := &ObservabilityOptions{}
	ctx := context.WithValue(req.Context(), observabilityOptionsKeyValue, obsOptions)
	req = req.WithContext(ctx)

	resp, err := handler.Intercept(pipeline, 0, req)
	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, 2, pipeline.calls)

	tracer, ok := tracerProvider.tracers[obsOptions.GetTracerInstrumentationName()]
	require.True(t, ok, "tracer should be created")
	require.Len(t, tracer.spans, 2, "should create intercept span and redirect 1 span")

	interceptSpan := tracer.spans[0]
	assert.Equal(t, "RedirectHandler_Intercept", interceptSpan.name)
	assert.True(t, interceptSpan.ended, "intercept span should end")

	redirectSpan := tracer.spans[1]
	assert.Equal(t, "RedirectHandler_Intercept - redirect 1", redirectSpan.name)
	assert.True(t, redirectSpan.ended, "redirect span should end")
	assert.Equal(t, interceptSpan, redirectSpan.parentSpan, "redirect span parent should be the intercept span")

	require.Len(t, pipeline.receivedReqs, 2)
	redirectReq := pipeline.receivedReqs[1]
	spanInContext := trace.SpanFromContext(redirectReq.Context())
	assert.Equal(t, redirectSpan, spanInContext, "redirected request context should carry the active redirect span")
}

func TestRedirectHandler_RecordsErrorOnMalformedLocation(t *testing.T) {
	tracerProvider := newRecordingTracerProvider()
	prevProvider := otel.GetTracerProvider()
	otel.SetTracerProvider(tracerProvider)
	defer otel.SetTracerProvider(prevProvider)

	handler := NewRedirectHandler()
	// Return 302 with unparseable Location header
	pipeline := &stubPipeline{
		response: &nethttp.Response{
			StatusCode: 302,
			Header: nethttp.Header{
				"Location": []string{"://bad-url"},
			},
		},
	}

	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/initial", nil)
	require.NoError(t, err)

	obsOptions := &ObservabilityOptions{}
	ctx := context.WithValue(req.Context(), observabilityOptionsKeyValue, obsOptions)
	req = req.WithContext(ctx)

	resp, err := handler.Intercept(pipeline, 0, req)
	assert.Error(t, err)
	assert.NotNil(t, resp)

	tracer, ok := tracerProvider.tracers[obsOptions.GetTracerInstrumentationName()]
	require.True(t, ok, "tracer should be created")
	require.NotEmpty(t, tracer.spans)

	interceptSpan := tracer.spans[0]
	assert.Equal(t, "RedirectHandler_Intercept", interceptSpan.name)
	assert.True(t, interceptSpan.ended)
	require.NotEmpty(t, interceptSpan.recordedErrors, "internal redirect error should be recorded on intercept span")
}

func TestRedirectHandler_DownstreamPipelineErrorBubblesUpWithoutDuplicateRecording(t *testing.T) {
	tracerProvider := newRecordingTracerProvider()
	prevProvider := otel.GetTracerProvider()
	otel.SetTracerProvider(tracerProvider)
	defer otel.SetTracerProvider(prevProvider)

	handler := NewRedirectHandler()
	expectedErr := errors.New("downstream connection reset")
	pipeline := &stubPipeline{err: expectedErr}

	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/initial", nil)
	require.NoError(t, err)

	obsOptions := &ObservabilityOptions{}
	ctx := context.WithValue(req.Context(), observabilityOptionsKeyValue, obsOptions)
	req = req.WithContext(ctx)

	resp, err := handler.Intercept(pipeline, 0, req)
	assert.ErrorIs(t, err, expectedErr)
	assert.Nil(t, resp)

	tracer, ok := tracerProvider.tracers[obsOptions.GetTracerInstrumentationName()]
	require.True(t, ok)
	require.NotEmpty(t, tracer.spans)

	interceptSpan := tracer.spans[0]
	assert.Equal(t, "RedirectHandler_Intercept", interceptSpan.name)
	assert.True(t, interceptSpan.ended)
	assert.Empty(t, interceptSpan.recordedErrors, "downstream pipeline errors should bubble up without duplicate recording on handler span")
}

func TestRedirectHandlerClosesIntermediateResponseBody(t *testing.T) {
	handler := NewRedirectHandler()
	bodyTracker := &trackingReadCloser{Reader: strings.NewReader("redirecting...")}
	redirectResp := &nethttp.Response{
		StatusCode: found,
		Header:     nethttp.Header{"Location": []string{"https://example.com/target"}},
		Body:       bodyTracker,
	}
	finalResp := &nethttp.Response{
		StatusCode: nethttp.StatusOK,
		Header:     nethttp.Header{},
	}
	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/source", nil)
	assert.NoError(t, err)

	callCount := 0
	pipeline := &dynamicPipeline{
		next: func(r *nethttp.Request, index int) (*nethttp.Response, error) {
			callCount++
			if callCount == 1 {
				return redirectResp, nil
			}
			return finalResp, nil
		},
	}
	resp, err := handler.Intercept(pipeline, 0, req)
	assert.NoError(t, err)
	assert.Equal(t, nethttp.StatusOK, resp.StatusCode)
	assert.True(t, bodyTracker.closed, "intermediate redirect response body should be closed")
}

func TestRedirectHandlerHonorsPerRequestHeaderScrubber(t *testing.T) {
	customScrubberCalled := false
	customScrubber := func(request *nethttp.Request, originalURL *url.URL) {
		customScrubberCalled = true
		request.Header.Del("X-Custom-Secret")
	}

	handler := NewRedirectHandler()
	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/source", nil)
	assert.NoError(t, err)
	req.Header.Set("X-Custom-Secret", "secret-value")

	opt := &RedirectHandlerOptions{
		MaxRedirects:          5,
		ScrubSensitiveHeaders: customScrubber,
	}
	ctx := context.WithValue(req.Context(), redirectKeyValue, opt)
	req = req.WithContext(ctx)

	resp := &nethttp.Response{
		StatusCode: found,
		Header:     nethttp.Header{"Location": []string{"https://example.com/target"}},
	}
	redirectReq, err := handler.getRedirectRequest(req, resp)
	assert.NoError(t, err)
	assert.True(t, customScrubberCalled)
	assert.Empty(t, redirectReq.Header.Get("X-Custom-Secret"))
}

func TestRedirectHandlerSkipsShouldRedirectWhenNotRedirecting(t *testing.T) {
	t.Run("non-redirect response", func(t *testing.T) {
		called := false
		handler := NewRedirectHandlerWithOptions(RedirectHandlerOptions{
			ShouldRedirect: func(req *nethttp.Request, res *nethttp.Response) bool {
				called = true
				return true
			},
		})
		req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/ok", nil)
		require.NoError(t, err)

		pipeline := &dynamicPipeline{
			next: func(r *nethttp.Request, index int) (*nethttp.Response, error) {
				return &nethttp.Response{
					StatusCode: nethttp.StatusOK,
					Header:     nethttp.Header{},
				}, nil
			},
		}

		resp, err := handler.Intercept(pipeline, 0, req)
		require.NoError(t, err)
		assert.Equal(t, nethttp.StatusOK, resp.StatusCode)
		assert.False(t, called, "ShouldRedirect must not be called for non-redirect responses")
	})

	t.Run("nil response", func(t *testing.T) {
		called := false
		handler := NewRedirectHandlerWithOptions(RedirectHandlerOptions{
			ShouldRedirect: func(req *nethttp.Request, res *nethttp.Response) bool {
				called = true
				return true
			},
		})
		req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/nil", nil)
		require.NoError(t, err)

		pipeline := &dynamicPipeline{
			next: func(r *nethttp.Request, index int) (*nethttp.Response, error) {
				return nil, nil
			},
		}

		resp, err := handler.Intercept(pipeline, 0, req)
		require.NoError(t, err)
		assert.Nil(t, resp)
		assert.False(t, called, "ShouldRedirect must not be called when response is nil")
	})

	t.Run("max redirects reached", func(t *testing.T) {
		calls := 0
		handler := NewRedirectHandlerWithOptions(RedirectHandlerOptions{
			MaxRedirects: 1,
			ShouldRedirect: func(req *nethttp.Request, res *nethttp.Response) bool {
				calls++
				return true
			},
		})
		req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com/start", nil)
		require.NoError(t, err)

		pipeline := &dynamicPipeline{
			next: func(r *nethttp.Request, index int) (*nethttp.Response, error) {
				return &nethttp.Response{
					StatusCode: found,
					Header:     nethttp.Header{"Location": []string{"https://example.com/next"}},
				}, nil
			},
		}

		resp, err := handler.Intercept(pipeline, 0, req)
		require.NoError(t, err)
		assert.Equal(t, found, resp.StatusCode)
		assert.Equal(t, 1, calls, "ShouldRedirect must only be called for eligible redirect hops")
	})
}

func TestDefaultScrubSensitiveHeaders_DefaultPorts(t *testing.T) {
	tests := []struct {
		name      string
		origURL   string
		targetURL string
		wantScrub bool
	}{
		{
			name:      "https explicit 443 to implicit 443 keeps headers",
			origURL:   "https://example.com:443/a",
			targetURL: "https://example.com/b",
			wantScrub: false,
		},
		{
			name:      "https implicit 443 to explicit 443 keeps headers",
			origURL:   "https://example.com/a",
			targetURL: "https://example.com:443/b",
			wantScrub: false,
		},
		{
			name:      "http explicit 80 to implicit 80 keeps headers",
			origURL:   "http://example.com:80/a",
			targetURL: "http://example.com/b",
			wantScrub: false,
		},
		{
			name:      "case-insensitive host and scheme with default port keeps headers",
			origURL:   "HTTPS://Example.COM:443/a",
			targetURL: "https://example.com/b",
			wantScrub: false,
		},
		{
			name:      "https non-default port to implicit 443 scrubs headers",
			origURL:   "https://example.com:8443/a",
			targetURL: "https://example.com/b",
			wantScrub: true,
		},
		{
			name:      "scheme downgrade with explicit port scrubs headers",
			origURL:   "https://example.com:443/a",
			targetURL: "http://example.com:80/b",
			wantScrub: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			origURL, err := url.Parse(tc.origURL)
			require.NoError(t, err)
			req, err := nethttp.NewRequest(nethttp.MethodGet, tc.targetURL, nil)
			require.NoError(t, err)
			req.Header.Set("Authorization", "Bearer token")
			req.Header.Set("Cookie", "session=abc")

			DefaultScrubSensitiveHeaders(req, origURL)

			if tc.wantScrub {
				assert.Empty(t, req.Header.Get("Authorization"))
				assert.Empty(t, req.Header.Get("Cookie"))
			} else {
				assert.Equal(t, "Bearer token", req.Header.Get("Authorization"))
				assert.Equal(t, "session=abc", req.Header.Get("Cookie"))
			}
		})
	}
}
