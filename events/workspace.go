package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

type WorkspaceUpdated struct {
	UserID int64  `json:"user_id"`
	Entity string `json:"entity"`
	Action string `json:"action"`
}

func (e WorkspaceUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{
		broadcast.Private(fmt.Sprintf("workspace.%d", e.UserID)),
	}
}
