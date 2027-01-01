package negotiate

import (
	"net/http"

	"github.com/gorilla/websocket"
)

// WsUpgradeWithUpgrader upgrades to websockets.
func WsUpgradeWithUpgrader(
	w *http.ResponseWriter,
	r *http.Request,
	up websocket.Upgrader,
) (err error) {
	var con *websocket.Conn
	if con, err = up.Upgrade(*w, r, nil); err != nil {
		return
	}
	cnv := &WsUpgradeResponseWriter{
		ResponseWriter:      *w,
		WebSocketConnection: con,
	}
	r.Body = &WsUpgradeBodyReaderCloser{
		WebSocketConnection: con,
	}
	*w = cnv
	go func() {
		<-r.Context().Done()
		_ = con.Close()
	}()
	return
}
