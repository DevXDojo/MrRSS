package freshrss

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSubscriptionRequiresExplicitConfirmation(t *testing.T) {
	for _, body := range []string{`{}`, `{"feed_id":1,"action":"unsubscribe"}`, `{"feed_id":1,"action":"other","confirmed":true}`} {
		w := httptest.NewRecorder()
		HandleSubscription(nil, w, httptest.NewRequest(http.MethodPost, "/api/miniflux/subscription", strings.NewReader(body)))
		if w.Code != 400 {
			t.Fatal(w.Code)
		}
	}
}
