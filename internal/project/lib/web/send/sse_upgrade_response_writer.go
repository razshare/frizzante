package send

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
)

type SseUpgradeResponseWriter struct {
	http.ResponseWriter
	EventName string
	EventId   int
}

func (w *SseUpgradeResponseWriter) Write(d []byte) (wrt int, err error) {
	var c int
	top := fmt.Sprintf("id: %d\r\nevent: %s\r\n", w.EventId, w.EventName)
	if c, err = w.ResponseWriter.Write([]byte(top)); err != nil {
		return
	}
	wrt += c
	for line := range bytes.SplitSeq(d, []byte("\r\n")) {
		if c, err = w.ResponseWriter.Write([]byte("data: ")); err != nil {
			return
		}
		wrt += c
		if c, err = w.ResponseWriter.Write(line); err != nil {
			return
		}
		wrt += c
		if c, err = w.ResponseWriter.Write([]byte("\r\n")); err != nil {
			return
		}
		wrt += c
	}
	if c, err = w.ResponseWriter.Write([]byte("\r\n")); err != nil {
		return
	}
	wrt += c
	var ok bool
	var fl http.Flusher
	if fl, ok = w.ResponseWriter.(http.Flusher); !ok {
		err = errors.New("send.EventContent: could not retrieve flusher")
		return
	}
	fl.Flush()
	w.EventId++
	return
}
