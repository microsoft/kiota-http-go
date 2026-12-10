package nethttplibrary

import (
	"context"
	"errors"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	abs "github.com/microsoft/kiota-abstractions-go"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func readAndClose(t *testing.T, body io.ReadCloser) string {
	t.Helper()
	require.NotNil(t, body)
	defer body.Close()
	content, err := io.ReadAll(body)
	require.NoError(t, err)
	return string(content)
}

func newEchoServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(nethttp.HandlerFunc(func(res nethttp.ResponseWriter, req *nethttp.Request) {
		requestBody, _ := io.ReadAll(req.Body)
		res.WriteHeader(200)
		res.Write([]byte("response:" + string(requestBody)))
	}))
	t.Cleanup(server.Close)
	return server
}

type erroringReadCloser struct{}

func (erroringReadCloser) Read(p []byte) (int, error) { return 0, errors.New("read failure") }
func (erroringReadCloser) Close() error               { return nil }

func TestItCreatesANewBodyInspectionHandler(t *testing.T) {
	handler := NewBodyInspectionHandler()
	assert.NotNil(t, handler)
	_, ok := any(handler).(Middleware)
	assert.True(t, ok, "handler does not implement Middleware")
}

func TestBodyInspectionOptionsImplementTheOptionInterface(t *testing.T) {
	options := NewBodyInspectionOptions()
	_, ok := any(options).(abs.RequestOption)
	assert.True(t, ok, "options does not implement RequestOption")
	assert.False(t, options.GetInspectRequestBody())
	assert.False(t, options.GetInspectResponseBody())
	assert.Nil(t, options.GetRequestBody())
	assert.Nil(t, options.GetResponseBody())
}

func TestBodyInspectionOptionsHandleNilReceiver(t *testing.T) {
	var options *BodyInspectionOptions
	assert.False(t, options.GetInspectRequestBody())
	assert.False(t, options.GetInspectResponseBody())
	assert.Nil(t, options.GetRequestBody())
	assert.Nil(t, options.GetResponseBody())
}

func TestItInspectsRequestAndResponseBodies(t *testing.T) {
	options := NewBodyInspectionOptions()
	options.InspectRequestBody = true
	options.InspectResponseBody = true
	handler := NewBodyInspectionHandlerWithOptions(*options)
	server := newEchoServer(t)
	req, err := nethttp.NewRequest(nethttp.MethodPost, server.URL, strings.NewReader("hello"))
	require.NoError(t, err)

	response, err := handler.Intercept(newNoopPipeline(), 0, req)
	require.NoError(t, err)

	// the original streams are still readable by the transport and the caller
	assert.Equal(t, "response:hello", readAndClose(t, response.Body))
	// the copies are exported on the original option value and can be read more than once
	assert.Equal(t, "hello", readAndClose(t, options.GetRequestBody()))
	assert.Equal(t, "hello", readAndClose(t, options.GetRequestBody()))
	assert.Equal(t, "response:hello", readAndClose(t, options.GetResponseBody()))
	assert.Equal(t, "response:hello", readAndClose(t, options.GetResponseBody()))
}

func TestItKeepsTheRequestBodyReplayable(t *testing.T) {
	options := NewBodyInspectionOptions()
	options.InspectRequestBody = true
	handler := NewBodyInspectionHandlerWithOptions(*options)
	req, err := nethttp.NewRequest(nethttp.MethodPost, "https://example.com", strings.NewReader("hello"))
	require.NoError(t, err)
	pipeline := &stubPipeline{response: &nethttp.Response{StatusCode: 200, Body: nethttp.NoBody}}

	_, err = handler.Intercept(pipeline, 0, req)
	require.NoError(t, err)

	require.NotNil(t, pipeline.receivedRequest.GetBody)
	replay, err := pipeline.receivedRequest.GetBody()
	require.NoError(t, err)
	assert.Equal(t, "hello", readAndClose(t, replay))
	assert.Equal(t, "hello", readAndClose(t, pipeline.receivedRequest.Body))
}

func TestItDoesNotInspectBodiesByDefault(t *testing.T) {
	handler := NewBodyInspectionHandler()
	server := newEchoServer(t)
	req, err := nethttp.NewRequest(nethttp.MethodPost, server.URL, strings.NewReader("hello"))
	require.NoError(t, err)

	response, err := handler.Intercept(newNoopPipeline(), 0, req)
	require.NoError(t, err)

	assert.Equal(t, "response:hello", readAndClose(t, response.Body))
	assert.Nil(t, handler.options.GetRequestBody())
	assert.Nil(t, handler.options.GetResponseBody())
}

func TestRequestOptionOverridesHandlerOption(t *testing.T) {
	handlerOptions := NewBodyInspectionOptions()
	handler := NewBodyInspectionHandlerWithOptions(*handlerOptions)
	requestOptions := NewBodyInspectionOptions()
	requestOptions.InspectResponseBody = true
	server := newEchoServer(t)
	req, err := nethttp.NewRequest(nethttp.MethodPost, server.URL, strings.NewReader("hello"))
	require.NoError(t, err)
	req = req.WithContext(context.WithValue(req.Context(), bodyInspectionKeyValue, requestOptions))

	response, err := handler.Intercept(newNoopPipeline(), 0, req)
	require.NoError(t, err)

	assert.Equal(t, "response:hello", readAndClose(t, response.Body))
	assert.Equal(t, "response:hello", readAndClose(t, requestOptions.GetResponseBody()))
	assert.Nil(t, requestOptions.GetRequestBody())
	assert.Nil(t, handlerOptions.GetResponseBody())
}

func TestZeroValueOptionsStillCaptureBodies(t *testing.T) {
	requestOptions := &BodyInspectionOptions{InspectRequestBody: true}
	req, err := nethttp.NewRequest(nethttp.MethodPost, "https://example.com", strings.NewReader("hello"))
	require.NoError(t, err)
	req = req.WithContext(context.WithValue(req.Context(), bodyInspectionKeyValue, requestOptions))
	pipeline := &stubPipeline{response: &nethttp.Response{StatusCode: 204}}

	_, err = NewBodyInspectionHandler().Intercept(pipeline, 0, req)
	require.NoError(t, err)

	assert.Equal(t, "hello", readAndClose(t, requestOptions.GetRequestBody()))
}

func TestItClearsBodiesFromAPreviousRequest(t *testing.T) {
	options := NewBodyInspectionOptions()
	options.InspectRequestBody = true
	options.InspectResponseBody = true
	handler := NewBodyInspectionHandlerWithOptions(*options)
	first, err := nethttp.NewRequest(nethttp.MethodPost, "https://example.com", strings.NewReader("first"))
	require.NoError(t, err)
	_, err = handler.Intercept(&stubPipeline{response: &nethttp.Response{
		StatusCode: 200,
		Body:       io.NopCloser(strings.NewReader("first response")),
	}}, 0, first)
	require.NoError(t, err)

	second, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com", nil)
	require.NoError(t, err)
	_, err = handler.Intercept(&stubPipeline{response: &nethttp.Response{StatusCode: 204, Body: nethttp.NoBody}}, 0, second)
	require.NoError(t, err)

	assert.Nil(t, options.GetRequestBody())
	assert.Nil(t, options.GetResponseBody())
}

func TestItReturnsResponseReadErrors(t *testing.T) {
	options := NewBodyInspectionOptions()
	options.InspectResponseBody = true
	handler := NewBodyInspectionHandlerWithOptions(*options)
	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com", nil)
	require.NoError(t, err)

	response, err := handler.Intercept(&stubPipeline{response: &nethttp.Response{
		StatusCode: 200,
		Body:       erroringReadCloser{},
	}}, 0, req)

	assert.Nil(t, response)
	assert.EqualError(t, err, "read failure")
	assert.Nil(t, options.GetResponseBody())
}

func TestItReturnsRequestReadErrors(t *testing.T) {
	options := NewBodyInspectionOptions()
	options.InspectRequestBody = true
	handler := NewBodyInspectionHandlerWithOptions(*options)
	req, err := nethttp.NewRequest(nethttp.MethodPost, "https://example.com", erroringReadCloser{})
	require.NoError(t, err)
	pipeline := &stubPipeline{response: &nethttp.Response{StatusCode: 200}}

	response, err := handler.Intercept(pipeline, 0, req)

	assert.Nil(t, response)
	assert.EqualError(t, err, "read failure")
	assert.Nil(t, pipeline.receivedRequest)
}

func TestItPassesPipelineErrorsThrough(t *testing.T) {
	options := NewBodyInspectionOptions()
	options.InspectResponseBody = true
	handler := NewBodyInspectionHandlerWithOptions(*options)
	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com", nil)
	require.NoError(t, err)
	pipelineErr := errors.New("network failure")

	_, err = handler.Intercept(&stubPipeline{err: pipelineErr}, 0, req)

	assert.ErrorIs(t, err, pipelineErr)
	assert.Nil(t, options.GetResponseBody())
}

func TestItRejectsANilRequest(t *testing.T) {
	_, err := NewBodyInspectionHandler().Intercept(newNoopPipeline(), 0, nil)
	assert.Error(t, err)
}

func TestBodyInspectionHandlerRecordsSpan(t *testing.T) {
	provider := newRecordingTracerProvider()
	original := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(original) })

	obsOptions := &ObservabilityOptions{}
	req, err := nethttp.NewRequest(nethttp.MethodGet, "https://example.com", nil)
	require.NoError(t, err)
	req = req.WithContext(context.WithValue(req.Context(), observabilityOptionsKeyValue, obsOptions))
	pipelineErr := errors.New("network failure")

	_, err = NewBodyInspectionHandler().Intercept(&stubPipeline{err: pipelineErr}, 0, req)
	require.ErrorIs(t, err, pipelineErr)

	tracer := provider.tracers[obsOptions.GetTracerInstrumentationName()]
	require.NotNil(t, tracer)
	require.Len(t, tracer.spans, 1)
	span := tracer.spans[0]
	assert.Equal(t, "BodyInspectionHandler_Intercept", span.name)
	assert.True(t, span.ended)
	assert.Contains(t, span.attributes, attribute.Bool("com.microsoft.kiota.handler.bodyInspection.enable", true))
	assert.Equal(t, []error{pipelineErr}, span.recordedErrors)
}

func TestSharedOptionsAreSafeForConcurrentUse(t *testing.T) {
	options := NewBodyInspectionOptions()
	options.InspectRequestBody = true
	options.InspectResponseBody = true
	handler := NewBodyInspectionHandlerWithOptions(*options)
	server := newEchoServer(t)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req, err := nethttp.NewRequest(nethttp.MethodPost, server.URL, strings.NewReader("hello"))
			if !assert.NoError(t, err) {
				return
			}
			response, err := handler.Intercept(newNoopPipeline(), 0, req)
			if assert.NoError(t, err) {
				response.Body.Close()
			}
			if body := options.GetResponseBody(); body != nil {
				body.Close()
			}
		}()
	}
	wg.Wait()
}
