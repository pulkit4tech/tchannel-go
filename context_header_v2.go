// Copyright (c) 2026 Uber Technologies, Inc.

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

import "golang.org/x/net/context"

type RequestHeader map[string]string

func (rh RequestHeader) Get(key string) (bool, string) {
	val, ok := rh[key]
	return ok, val
}

// ContextWithHeadersV2 is a Context which contains request and response headers.
type ContextWithHeadersV2 interface {
	context.Context

	// Headers returns the call request headers.
	Headers() RequestHeader

	// ResponseHeaders returns the call response headers.
	ResponseHeaders() map[string]string

	// SetResponseHeaders sets the given response headers on the context.
	SetResponseHeaders(map[string]string)

	// Child creates a child context which stores headers separately from
	// the parent context.
	Child() ContextWithHeadersV2
}

type headerCtxV2 struct {
	context.Context
}

// headersContainerV2 stores the headers, and is itself stored in the context under `contextKeyHeaders`
type headersContainerV2 struct {
	reqHeaders  RequestHeader
	respHeaders map[string]string
}

func (c headerCtxV2) headers() *headersContainerV2 {
	if h, ok := c.Value(contextKeyHeaders).(*headersContainerV2); ok {
		return h
	}
	return nil
}

// Headers gets application headers out of the context.
func (c headerCtxV2) Headers() RequestHeader {
	if h := c.headers(); h != nil {
		return h.reqHeaders
	}
	return nil
}

// ResponseHeaders returns the response headers.
func (c headerCtxV2) ResponseHeaders() map[string]string {
	if h := c.headers(); h != nil {
		return h.respHeaders
	}
	return nil
}

// SetResponseHeaders sets the response headers.
func (c headerCtxV2) SetResponseHeaders(headers map[string]string) {
	if h := c.headers(); h != nil {
		h.respHeaders = headers
		return
	}
	panic("SetResponseHeaders called on ContextWithHeaders not created via WrapWithHeaders")
}

// Child creates a child context with a separate container for headers.
func (c headerCtxV2) Child() ContextWithHeadersV2 {
	var headersCopy headersContainerV2
	if h := c.headers(); h != nil {
		headersCopy = *h
	}

	return WrapV2(context.WithValue(c.Context, contextKeyHeaders, &headersCopy))
}

// WrapV2 wraps an existing context.Context into a ContextWithHeadersV2.
// If the underlying context has headers, they are preserved.
func WrapV2(ctx context.Context) ContextWithHeadersV2 {
	hctx := headerCtxV2{Context: ctx}
	if h := hctx.headers(); h != nil {
		return hctx
	}

	// If there is no header container, we should create an empty one.
	return WrapWithHeadersV2(ctx, nil)
}

// WrapWithHeadersV2 returns a Context that can be used to make a call with request headers.
// If the parent `ctx` is already an instance of ContextWithHeadersV2, its existing headers
// will be ignored. In order to merge new headers with parent headers, use ContextBuilder.
func WrapWithHeadersV2(ctx context.Context, headers map[string]string) ContextWithHeadersV2 {
	h := &headersContainerV2{
		reqHeaders: headers,
	}
	newCtx := context.WithValue(ctx, contextKeyHeaders, h)
	return headerCtxV2{Context: newCtx}
}
