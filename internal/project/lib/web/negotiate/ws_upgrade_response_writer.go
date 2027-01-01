package negotiate

import (
	"net/http"

	"github.com/gorilla/websocket"
)

type WsUpgradeResponseWriter struct {
	http.ResponseWriter
	WebSocketConnection *websocket.Conn
}

func (writer *WsUpgradeResponseWriter) Write(d []byte) (c int, err error) {
	c = len(d)
	err = writer.WebSocketConnection.WriteMessage(websocket.TextMessage, d)
	return
}
