package negotiate

import (
	"io"

	"github.com/gorilla/websocket"
)

type WsUpgradeBodyReaderCloser struct {
	io.ReadCloser
	WebSocketConnection *websocket.Conn
	Reader              io.Reader
}

func (c WsUpgradeBodyReaderCloser) Read(buf []byte) (int, error) {
	_, r, _ := c.WebSocketConnection.NextReader()
	return r.Read(buf)
}

func (c WsUpgradeBodyReaderCloser) Close() error {
	return c.Close()
}
