// Copyright (c) 2015 Uber Technologies, Inc.

// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package tchannel

import (
	"golang.org/x/net/context"
	"strings"
)

type Header interface {
	// Get gets the header with the given key. It returns the value of the header and true if the header was present, and an empty string and false if the header was not present.
	Get(key string) (string, bool)
	// Set sets the header with the given key to the given value. It returns true if the header was set, and false if the header was not set (e.g. if the header is read-only).
	Set(key, val string) bool
	// Del deletes the header with the given key. It returns true if the header was present and deleted, and false if the header was not present.
	Del(key string) bool
	// Keys returns the keys of the headers. Modifying the returned slice may not modify the underlying headers, and may not be thread safe.
	Keys() []string
	// ToMap returns the headers as a map[string]string. Modifying the returned map may not modify the underlying headers, and may not be thread safe.
	// don't use this unless you know what you're doing. This is for internal use only, and may be removed in the future.
	ToMap() map[string]string
}

var (
	_ Header = (*RequestHeader)(nil)
)

// RequestHeader is a custom type for request headers, which provides a Get method to retrieve header values.
type RequestHeader struct {
	store map[string]string
}

func newRequestHeaders(headers map[string]string) *RequestHeader {
	store := make(map[string]string, len(headers))
	for key, value := range headers {
		store[strings.ToLower(key)] = value
	}
	return &RequestHeader{store: store}
}

// Get retrieves the value of the header with the given key. It returns the value and true if the header was present, and an empty string and false if the header was not present.
func (rh RequestHeader) Get(key string) (string, bool) {
	value, ok := rh.store[strings.ToLower(key)]
	return value, ok
}

// Set sets the header with the given key to the given value. It returns true if the header was set, and false if the header was not set (e.g. if the header is read-only).
func (rh RequestHeader) Set(key, val string) bool {
	if rh.store == nil {
		rh.store = make(map[string]string)
	}
	rh.store[strings.ToLower(key)] = val
	return true
}

// Del deletes the header with the given key. It returns true if the header was present and deleted, and false if the header was not present.
func (rh RequestHeader) Del(key string) bool {
	if rh.store == nil {
		return false
	}
	if _, ok := rh.store[key]; ok {
		delete(rh.store, key)
		return true
	}
	return false
}

// Keys returns the keys of the headers. Modifying the returned slice may not modify the underlying headers, and may not be thread safe.
func (rh RequestHeader) Keys() []string {
	keys := make([]string, 0, len(rh.store))
	for key := range rh.store {
		keys = append(keys, key)
	}
	return keys
}

// ToMap returns the headers as a map[string]string. Modifying the returned map may not modify the underlying headers, and may not be thread safe.
func (rh RequestHeader) ToMap() map[string]string {
	storeCopy := make(map[string]string, len(rh.store))
	for key, value := range rh.store {
		storeCopy[key] = value
	}
	return storeCopy
}

// ContextWithHeaders is a Context which contains request and response headers.
type ContextWithHeaders interface {
	context.Context

	// Headers returns the call request headers.
	Headers() map[string]string

	// HeadersV2 return the custom type
	HeadersV2() *RequestHeader

	// ResponseHeaders returns the call response headers.
	ResponseHeaders() map[string]string

	// SetResponseHeaders sets the given response headers on the context.
	SetResponseHeaders(map[string]string)

	// Child creates a child context which stores headers separately from
	// the parent context.
	Child() ContextWithHeaders
}

type headerCtx struct {
	context.Context
}

// headersContainer stores the headers, and is itself stored in the context under `contextKeyHeaders`
type headersContainer struct {
	reqHeadersV2 *RequestHeader
	reqHeaders   map[string]string
	respHeaders  map[string]string
}

func (c headerCtx) headers() *headersContainer {
	if h, ok := c.Value(contextKeyHeaders).(*headersContainer); ok {
		return h
	}
	return nil
}

// Headers gets application headers out of the context.
func (c headerCtx) Headers() map[string]string {
	if h := c.headers(); h != nil {
		return h.reqHeaders
	}
	return nil
}

// HeadersV2 ...
func (c headerCtx) HeadersV2() *RequestHeader {
	if h := c.headers(); h != nil {
		return h.reqHeadersV2
	}
	return nil
}

// ResponseHeaders returns the response headers.
func (c headerCtx) ResponseHeaders() map[string]string {
	if h := c.headers(); h != nil {
		return h.respHeaders
	}
	return nil
}

// SetResponseHeaders sets the response headers.
func (c headerCtx) SetResponseHeaders(headers map[string]string) {
	if h := c.headers(); h != nil {
		h.respHeaders = headers
		return
	}
	panic("SetResponseHeaders called on ContextWithHeaders not created via WrapWithHeaders")
}

// Child creates a child context with a separate container for headers.
func (c headerCtx) Child() ContextWithHeaders {
	var headersCopy headersContainer
	if h := c.headers(); h != nil {
		headersCopy = *h
	}

	return Wrap(context.WithValue(c.Context, contextKeyHeaders, &headersCopy))
}

// Wrap wraps an existing context.Context into a ContextWithHeaders.
// If the underlying context has headers, they are preserved.
func Wrap(ctx context.Context) ContextWithHeaders {
	hctx := headerCtx{Context: ctx}
	if h := hctx.headers(); h != nil {
		return hctx
	}

	// If there is no header container, we should create an empty one.
	return WrapWithHeaders(ctx, nil)
}

// WrapWithHeaders returns a Context that can be used to make a call with request headers.
// If the parent `ctx` is already an instance of ContextWithHeaders, its existing headers
// will be ignored. In order to merge new headers with parent headers, use ContextBuilder.
func WrapWithHeaders(ctx context.Context, headers map[string]string) ContextWithHeaders {
	h := &headersContainer{
		reqHeaders:   headers,
		reqHeadersV2: newRequestHeaders(headers),
	}
	newCtx := context.WithValue(ctx, contextKeyHeaders, h)
	return headerCtx{Context: newCtx}
}

// WithoutHeaders hides any TChannel headers from the given context.
func WithoutHeaders(ctx context.Context) context.Context {
	return context.WithValue(context.WithValue(ctx, contextKeyTChannel, nil), contextKeyHeaders, nil)
}
