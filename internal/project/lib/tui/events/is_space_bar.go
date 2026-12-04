package events

import "github.com/razshare/frizzante/v2/internal/project/lib/tui/keys"

func IsSpaceBar(event Event) bool {
	return IsKey(event, keys.SpaceBar)
}
