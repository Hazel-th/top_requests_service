package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"top_req_service/internal/domain"
	"top_req_service/internal/top"
)

type fakeTopProvider struct {
	cached top.CachedTop
	limit  int
}

type fakeStopListManager struct {
	items   []string
	added   string
	removed string
	addErr  error
}

func (f *fakeTopProvider) Top(limit int) top.CachedTop {
	f.limit = limit
	return f.cached
}

func (f *fakeStopListManager) Add(query string) (string, error) {
	f.added = query
	if f.addErr != nil {
		return "", f.addErr
	}
	return strings.TrimSpace(strings.ToLower(query)), nil
}

func (f *fakeStopListManager) Remove(query string) (string, error) {
	f.removed = query
	return strings.TrimSpace(strings.ToLower(query)), nil
}

func (f *fakeStopListManager) Snapshot() []string {
	return f.items
}

func TestHandlerReturnsTopSearches(t *testing.T) {
	generatedAt := time.Date(2026, 5, 25, 12, 0, 0, 0, time.UTC)
	provider := &fakeTopProvider{
		cached: top.CachedTop{
			Items:       []domain.TopItem{{Query: "iphone", Count: 2}},
			GeneratedAt: generatedAt,
		},
	}
	handler := NewHandler(provider, &fakeStopListManager{}, 300, 10, 1000).Routes()

	req := httptest.NewRequest(http.MethodGet, "/v1/top-searches?limit=5", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if provider.limit != 5 {
		t.Fatalf("provider limit = %d, want 5", provider.limit)
	}

	var got topSearchesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.WindowSeconds != 300 {
		t.Fatalf("window_seconds = %d, want 300", got.WindowSeconds)
	}
	if got.GeneratedAt != generatedAt.Format(time.RFC3339Nano) {
		t.Fatalf("generated_at = %q, want %q", got.GeneratedAt, generatedAt.Format(time.RFC3339Nano))
	}
	if len(got.Items) != 1 || got.Items[0].Query != "iphone" || got.Items[0].Count != 2 {
		t.Fatalf("items = %#v, want iphone count 2", got.Items)
	}
}

func TestHandlerReturnsEmptyItemsArrayAndUsesDefaultLimit(t *testing.T) {
	provider := &fakeTopProvider{}
	handler := NewHandler(provider, &fakeStopListManager{}, 300, 10, 1000).Routes()

	req := httptest.NewRequest(http.MethodGet, "/v1/top-searches", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if provider.limit != 10 {
		t.Fatalf("provider limit = %d, want 10", provider.limit)
	}
	if !json.Valid(rec.Body.Bytes()) {
		t.Fatalf("response is not valid JSON: %s", rec.Body.String())
	}
	if got := rec.Body.String(); !strings.Contains(got, `"items":[]`) {
		t.Fatalf("response = %s, want items to be an empty array", got)
	}
}

func TestHandlerRejectsInvalidLimit(t *testing.T) {
	provider := &fakeTopProvider{}
	handler := NewHandler(provider, &fakeStopListManager{}, 300, 10, 1000).Routes()

	for _, url := range []string{
		"/v1/top-searches?limit=abc",
		"/v1/top-searches?limit=0",
		"/v1/top-searches?limit=1001",
	} {
		req := httptest.NewRequest(http.MethodGet, url, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s status = %d, want %d", url, rec.Code, http.StatusBadRequest)
		}
	}
}

func TestHandlerReturnsHealth(t *testing.T) {
	handler := NewHandler(&fakeTopProvider{}, &fakeStopListManager{}, 300, 10, 1000).Routes()

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); !strings.Contains(got, `"status":"ok"`) {
		t.Fatalf("response = %s, want status ok", got)
	}
}

func TestHandlerReturnsStopList(t *testing.T) {
	stopList := &fakeStopListManager{items: []string{"casino", "spam"}}
	handler := NewHandler(&fakeTopProvider{}, stopList, 300, 10, 1000).Routes()

	req := httptest.NewRequest(http.MethodGet, "/v1/stop-list", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got stopListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Count != 2 {
		t.Fatalf("count = %d, want 2", got.Count)
	}
	if len(got.Items) != 2 || got.Items[0] != "casino" || got.Items[1] != "spam" {
		t.Fatalf("items = %#v, want casino and spam", got.Items)
	}
}

func TestHandlerAddsStopListQuery(t *testing.T) {
	stopList := &fakeStopListManager{}
	handler := NewHandler(&fakeTopProvider{}, stopList, 300, 10, 1000).Routes()

	req := httptest.NewRequest(http.MethodPost, "/v1/stop-list", strings.NewReader(`{"query":"  CaSiNo "}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if stopList.added != "  CaSiNo " {
		t.Fatalf("added query = %q, want original request value", stopList.added)
	}

	var got stopListMutationResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Query != "casino" {
		t.Fatalf("query = %q, want %q", got.Query, "casino")
	}
}

func TestHandlerDeletesStopListQuery(t *testing.T) {
	stopList := &fakeStopListManager{}
	handler := NewHandler(&fakeTopProvider{}, stopList, 300, 10, 1000).Routes()

	req := httptest.NewRequest(http.MethodDelete, "/v1/stop-list?query=CaSiNo", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if stopList.removed != "CaSiNo" {
		t.Fatalf("removed query = %q, want original request value", stopList.removed)
	}
}

func TestHandlerRejectsInvalidStopListJSON(t *testing.T) {
	handler := NewHandler(&fakeTopProvider{}, &fakeStopListManager{}, 300, 10, 1000).Routes()

	req := httptest.NewRequest(http.MethodPost, "/v1/stop-list", strings.NewReader(`{`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestHandlerRejectsInvalidStopListQuery(t *testing.T) {
	stopList := &fakeStopListManager{addErr: errors.New("query is required")}
	handler := NewHandler(&fakeTopProvider{}, stopList, 300, 10, 1000).Routes()

	req := httptest.NewRequest(http.MethodPost, "/v1/stop-list", strings.NewReader(`{"query":"   "}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if got := rec.Body.String(); !strings.Contains(got, `"query is required"`) {
		t.Fatalf("response = %s, want query validation error", got)
	}
}
