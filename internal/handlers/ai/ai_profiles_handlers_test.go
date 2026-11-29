package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"MrRSS/internal/database"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/models"
)

func TestDraftProfileConnectionUsesDraftFieldsAndKeepsSavedKeyOnSameOrigin(t *testing.T) {
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	var seen atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if request.Model != "new-model" || r.URL.Path != "/draft/chat/completions" || r.Header.Get("X-Draft") != "yes" {
			t.Error("test didn't send the draft preferences")
		}
		want := "Bearer stored-fixture"
		if seen.Add(1) == 2 {
			want = "Bearer changed-fixture"
		}
		if r.Header.Get("Authorization") != want {
			t.Error("test picked the wrong key")
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"OK"}}],"usage":{"total_tokens":12}}`)
	}))
	defer provider.Close()
	id, err := db.CreateAIProfile(&models.AIProfile{Name: "Saved", Endpoint: provider.URL + "/old/chat/completions", Model: "old-model", APIKey: "stored-fixture"})
	if err != nil {
		t.Fatal(err)
	}
	h := core.NewHandler(db, nil, nil, nil)
	draft := ProfileTestRequest{ProfileID: id, Endpoint: provider.URL + "/draft/chat/completions", Model: "new-model", CustomHeaders: `{"X-Draft":"yes"}`}
	post := func() ProfileTestResult {
		t.Helper()
		body, _ := json.Marshal(draft)
		w := httptest.NewRecorder()
		HandleTestAIProfileConfig(h, w, httptest.NewRequest(http.MethodPost, "/api/ai/profiles/test-config", bytes.NewReader(body)))
		var out ProfileTestResult
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if !post().ConnectionSuccess {
		t.Fatal("saved key was not reused")
	}
	draft.APIKey = "changed-fixture"
	if !post().ConnectionSuccess {
		t.Fatal("changed key was not used")
	}
	draft.APIKey, draft.Endpoint = "", "https://other-origin.invalid/v1/chat/completions"
	if out := post(); out.ErrorCode != "saved_key_endpoint_changed" || seen.Load() != 2 {
		t.Fatalf("unexpected result %+v", out)
	}
	stored, err := db.GetAIProfile(id)
	if err != nil || stored.Model != "old-model" || stored.APIKey != "stored-fixture" {
		t.Fatal("testing changed the stored profile")
	}
	if usage, _ := h.AITracker.GetCurrentUsage(); usage != 24 {
		t.Fatalf("usage = %d", usage)
	}
}

type profileInvalidatingTranslator struct{ calls int }

func (t *profileInvalidatingTranslator) Translate(text, targetLang string) (string, error) {
	return text, nil
}
func (t *profileInvalidatingTranslator) InvalidateCache() { t.calls++ }

func TestProfileChangesInvalidateTranslationClient(t *testing.T) {
	for _, operation := range []string{"create", "update", "delete", "default", "invalid update"} {
		t.Run(operation, func(t *testing.T) {
			db, err := database.NewDB(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if err := db.Init(); err != nil {
				t.Fatal(err)
			}
			id, err := db.CreateAIProfile(&models.AIProfile{Name: "Existing", Endpoint: "http://localhost:11434/v1", Model: "local", IsDefault: true})
			if err != nil {
				t.Fatal(err)
			}
			h := core.NewHandler(db, nil, nil, nil)
			translator := &profileInvalidatingTranslator{}
			h.Translator = translator
			path := fmt.Sprintf("/api/ai/profiles/%d", id)
			method := http.MethodPut
			handler := HandleUpdateAIProfile
			body := `{"name":"Changed","endpoint":"http://localhost:11434/v1","model":"local"}`
			wantStatus, wantCalls := http.StatusOK, 1
			switch operation {
			case "create":
				method, path, handler, wantStatus = http.MethodPost, "/api/ai/profiles", HandleCreateAIProfile, http.StatusCreated
			case "delete":
				method, handler, wantStatus = http.MethodDelete, HandleDeleteAIProfile, http.StatusNoContent
			case "default":
				method, path, handler = http.MethodPost, path+"/default", HandleSetDefaultAIProfile
			case "invalid update":
				body, wantStatus, wantCalls = `{}`, http.StatusBadRequest, 0
			}
			w := httptest.NewRecorder()
			handler(h, w, httptest.NewRequest(method, path, strings.NewReader(body)))
			if w.Code != wantStatus || translator.calls != wantCalls {
				t.Fatalf("status/calls = %d/%d, want %d/%d", w.Code, translator.calls, wantStatus, wantCalls)
			}
		})
	}
}
