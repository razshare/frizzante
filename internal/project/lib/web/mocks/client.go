package mocks

import (
	"io"
	"net/http"
)

type ResponseWriter struct {
	http.ResponseWriter
	MockHeader     http.Header
	MockStatusCode int
	MockBytes      []byte
}

func (m *ResponseWriter) Header() http.Header {
	return m.MockHeader
}

func (m *ResponseWriter) Write(d []byte) (int, error) {
	m.MockBytes = append(m.MockBytes, d...)
	return len(d), nil
}

func (m *ResponseWriter) WriteHeader(s int) {
	m.MockStatusCode = s
}

func (m *ResponseWriter) Flush() {
	// Noop.
}

type RequestBody struct {
	MockBuffer []byte
}

func (b *RequestBody) Read(p []byte) (int, error) {
	if len(b.MockBuffer) == 0 {
		return 0, io.EOF
	}
	c := copy(p, b.MockBuffer)
	b.MockBuffer = make([]byte, 0)
	return c, nil
}

func (b *RequestBody) Close() error {
	// Noop.
	return nil
}

func NewExchange() (r *http.Request, w *ResponseWriter) {
	r = &http.Request{
		Header: map[string][]string{},
		Body: &RequestBody{
			MockBuffer: make([]byte, 1024),
		},
	}
	w = &ResponseWriter{
		MockHeader: map[string][]string{},
		MockBytes:  make([]byte, 0),
	}
	return
}
