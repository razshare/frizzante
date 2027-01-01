package negotiate

import (
	"net/http"

	"github.com/gorilla/websocket"
)

// WsUpgrade upgrades to websockets.
func WsUpgrade(w *http.ResponseWriter, r *http.Request) error {
	return WsUpgradeWithUpgrader(w, r, websocket.Upgrader{
		ReadBufferSize:  10240, // 10KB
		WriteBufferSize: 10240, // 10KB
	})
}
