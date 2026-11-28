package events

import (
	"context"
	"sync"
)

type EventSource interface {
	Listen(ctx context.Context, events chan EventSyncRequest, wg *sync.WaitGroup) error
}

// EventSyncRequest asks fetcharr to sync. Sources get no reply, a successful send means the request was accepted.
type EventSyncRequest struct {
	Source   string
	Metadata string
}
