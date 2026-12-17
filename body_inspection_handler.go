package nethttplibrary

import (
	"bytes"
	"errors"
	"io"
	nethttp "net/http"
	"sync"

	abstractions "github.com/microsoft/kiota-abstractions-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// BodyInspectionOptions is the options to use when inspecting request and response bodies.
//
// Inspecting a body makes an in-memory copy of it, which increases memory usage;
// only enable it for the requests that need it.
type BodyInspectionOptions struct {
	// InspectRequestBody indicates whether the request body should be copied for inspection.
	InspectRequestBody bool
	// InspectResponseBody indicates whether the response body should be copied for inspection.
	InspectResponseBody bool
	// captured holds the copied bodies. It is a pointer so copies of the options
	// (like the one held by the handler) export the bodies on the original value.
	captured *inspectedBodies
}

type inspectedBodies struct {
	mutex        sync.RWMutex
	requestBody  []byte
	responseBody []byte
}

var bodyInspectionInitMutex sync.Mutex

var bodyInspectionKeyValue = abstractions.RequestOptionKey{
	Key: "nethttplibrary.BodyInspectionOptions",
}

// NewBodyInspectionOptions creates a new BodyInspectionOptions with both inspections disabled
func NewBodyInspectionOptions() *BodyInspectionOptions {
	return &BodyInspectionOptions{captured: &inspectedBodies{}}
}

// GetKey returns the key for the BodyInspectionOptions
func (o *BodyInspectionOptions) GetKey() abstractions.RequestOptionKey {
	return bodyInspectionKeyValue
}

// GetInspectRequestBody returns true if the request body should be inspected
func (o *BodyInspectionOptions) GetInspectRequestBody() bool {
	if o == nil {
		return false
	}
	return o.InspectRequestBody
}

// GetInspectResponseBody returns true if the response body should be inspected
func (o *BodyInspectionOptions) GetInspectResponseBody() bool {
	if o == nil {
		return false
	}
	return o.InspectResponseBody
}

// GetRequestBody returns a new reader over a copy of the last inspected request body,
// or nil if no request body was inspected.
// The reader is positioned at the start of the body. Callers are responsible for closing it.
func (o *BodyInspectionOptions) GetRequestBody() io.ReadCloser {
	if o == nil {
		return nil
	}
	captured := o.getCaptured()
	captured.mutex.RLock()
	defer captured.mutex.RUnlock()
	return newBodyReader(captured.requestBody)
}

// GetResponseBody returns a new reader over a copy of the last inspected response body,
// or nil if no response body was inspected.
// The reader is positioned at the start of the body. Callers are responsible for closing it.
func (o *BodyInspectionOptions) GetResponseBody() io.ReadCloser {
	if o == nil {
		return nil
	}
	captured := o.getCaptured()
	captured.mutex.RLock()
	defer captured.mutex.RUnlock()
	return newBodyReader(captured.responseBody)
}

func newBodyReader(body []byte) io.ReadCloser {
	if body == nil {
		return nil
	}
	return io.NopCloser(bytes.NewReader(body))
}

func (o *BodyInspectionOptions) getCaptured() *inspectedBodies {
	bodyInspectionInitMutex.Lock()
	defer bodyInspectionInitMutex.Unlock()
	if o.captured == nil {
		o.captured = &inspectedBodies{}
	}
	return o.captured
}

func (o *BodyInspectionOptions) setRequestBody(body []byte) {
	captured := o.getCaptured()
	captured.mutex.Lock()
	defer captured.mutex.Unlock()
	captured.requestBody = body
}

func (o *BodyInspectionOptions) setResponseBody(body []byte) {
	captured := o.getCaptured()
	captured.mutex.Lock()
	defer captured.mutex.Unlock()
	captured.responseBody = body
}

// BodyInspectionHandler allows inspecting the request and response bodies via a request option.
// The bodies are copied in memory and the original streams are replaced with readers over
// the copies, so later middleware and the caller can still read them.
type BodyInspectionHandler struct {
	options BodyInspectionOptions
}

// NewBodyInspectionHandler creates a new BodyInspectionHandler with default options
func NewBodyInspectionHandler() *BodyInspectionHandler {
	return NewBodyInspectionHandlerWithOptions(*NewBodyInspectionOptions())
}

// NewBodyInspectionHandlerWithOptions creates a new BodyInspectionHandler with the given options.
// Use options created with NewBodyInspectionOptions to read the bodies back from them.
func NewBodyInspectionHandlerWithOptions(options BodyInspectionOptions) *BodyInspectionHandler {
	handler := &BodyInspectionHandler{options: options}
	handler.options.getCaptured()
	return handler
}

// Intercept implements the interface and copies the request and response bodies.
func (middleware *BodyInspectionHandler) Intercept(pipeline Pipeline, middlewareIndex int, req *nethttp.Request) (*nethttp.Response, error) {
	if req == nil {
		return nil, errors.New("req cannot be nil")
	}
	obsOptions := GetObservabilityOptionsFromRequest(req)
	ctx := req.Context()
	var span trace.Span
	if obsOptions != nil {
		ctx, span = otel.GetTracerProvider().Tracer(obsOptions.GetTracerInstrumentationName()).Start(ctx, "BodyInspectionHandler_Intercept")
		span.SetAttributes(attribute.Bool("com.microsoft.kiota.handler.bodyInspection.enable", true))
		defer span.End()
		req = req.WithContext(ctx)
	}
	reqOption, ok := req.Context().Value(bodyInspectionKeyValue).(*BodyInspectionOptions)
	if !ok || reqOption == nil {
		reqOption = &middleware.options
	}

	// clear the bodies of a previous request so they are never mistaken for this one's
	reqOption.setRequestBody(nil)
	reqOption.setResponseBody(nil)
	if reqOption.GetInspectRequestBody() {
		body, err := copyRequestBody(req)
		if err != nil {
			if span != nil {
				span.RecordError(err)
			}
			return nil, err
		}
		reqOption.setRequestBody(body)
	}

	response, err := pipeline.Next(req, middlewareIndex)
	if err != nil {
		if span != nil {
			span.RecordError(err)
		}
		return response, err
	}

	if response != nil && reqOption.GetInspectResponseBody() {
		body, err := copyResponseBody(response)
		if err != nil {
			if span != nil {
				span.RecordError(err)
			}
			return nil, err
		}
		reqOption.setResponseBody(body)
	}
	return response, nil
}

// copyRequestBody reads the request body and replaces it with a reader over the copy.
// It returns nil when the request has no body.
func copyRequestBody(req *nethttp.Request) ([]byte, error) {
	if req.Body == nil || req.Body == nethttp.NoBody {
		return nil, nil
	}
	body, err := io.ReadAll(req.Body)
	closeErr := req.Body.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, err
	}
	req.Body = io.NopCloser(bytes.NewReader(body))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}
	return body, nil
}

// copyResponseBody reads the response body and replaces it with a reader over the copy.
// It returns nil when the response has no body.
func copyResponseBody(response *nethttp.Response) ([]byte, error) {
	if response.Body == nil || response.Body == nethttp.NoBody {
		return nil, nil
	}
	body, err := io.ReadAll(response.Body)
	closeErr := response.Body.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, err
	}
	response.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}
