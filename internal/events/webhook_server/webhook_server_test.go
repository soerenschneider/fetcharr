package webhook_server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/soerenschneider/fetcharr/internal/events"
)

func TestHandler(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		eventChan  chan events.EventSyncRequest
		wantStatus int
		wantEvent  bool
	}{
		{
			name:       "event accepted",
			method:     http.MethodPost,
			eventChan:  make(chan events.EventSyncRequest, 1),
			wantStatus: http.StatusOK,
			wantEvent:  true,
		},
		{
			name:       "nobody reading events",
			method:     http.MethodPost,
			eventChan:  make(chan events.EventSyncRequest),
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name:       "wrong method",
			method:     http.MethodGet,
			eventChan:  make(chan events.EventSyncRequest, 1),
			wantStatus: http.StatusMethodNotAllowed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := &WebhookServer{eventChan: tt.eventChan}
			rec := httptest.NewRecorder()

			server.handler(rec, httptest.NewRequest(tt.method, defaultPath, nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if gotEvent := len(tt.eventChan) == 1; gotEvent != tt.wantEvent {
				t.Errorf("event queued = %v, want %v", gotEvent, tt.wantEvent)
			}
		})
	}
}
