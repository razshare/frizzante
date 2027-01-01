package guards

import (
	"net/http"

	"github.com/razshare/frizzante/v2/internal/project/lib/web/scopes"
)

type Handler func(s scopes.Scope, r *http.Request, w http.ResponseWriter, ok func())
