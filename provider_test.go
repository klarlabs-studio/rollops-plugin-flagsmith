package flagsmith

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.klarlabs.de/rollops/pkg/plugin"
)

const digest = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestReviewedHTTP(t *testing.T) {
	const endpoint = "/api/__future__/environments/7/features/42/reviewed-publication/"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != endpoint || r.Header.Get("Authorization") != "Api-Key test-key" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"enabled": true, "percentage": 0, "revision": digest,
			})
		case http.MethodPost:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil ||
				body["percentage"] != float64(25) || body["enabled"] != false ||
				body["expected_revision"] != digest || body["request_key"] != digest {
				t.Errorf("unexpected update %v, error %v", body, err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"enabled": false, "percentage": 25, "revision": digest,
			})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(server.Close)

	p := Provider{BaseURL: server.URL, Token: "test-key", HTTP: server.Client()}
	ref := plugin.FlagRef{Flag: "42", Environment: "7"}
	snapshot, err := p.InspectFlag(t.Context(), ref)
	if err != nil || snapshot.Revision != digest || snapshot.Value != (plugin.FlagValue{}) {
		t.Fatalf("inspect got %+v, error %v", snapshot, err)
	}

	value := plugin.FlagValue{Percentage: 25, Disabled: true}
	result, err := p.ApplyReviewedFlag(t.Context(), plugin.FlagUpdate{
		Ref: ref, ExpectedRevision: digest, Key: digest, Desired: value,
	})
	if err != nil || result.Validate(value) != nil || result.Snapshot == nil {
		t.Fatalf("apply got %+v, error %v", result, err)
	}
}

func TestReviewedApplyConflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
	}))
	t.Cleanup(server.Close)
	p := Provider{BaseURL: server.URL, Token: "test-key", HTTP: server.Client()}
	result, err := p.ApplyReviewedFlag(t.Context(), plugin.FlagUpdate{
		Ref:              plugin.FlagRef{Flag: "42", Environment: "7"},
		ExpectedRevision: digest, Key: digest,
	})
	if err != nil || !result.Conflict || result.Snapshot != nil {
		t.Fatalf("apply got %+v, error %v", result, err)
	}
}

func TestInvalidReferencesAndRedirect(t *testing.T) {
	destination := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("followed a redirect with a credential")
	}))
	t.Cleanup(destination.Close)
	original := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/__future__/environments/7/features/42/reviewed-publication/" {
			t.Error("sent a request for an invalid reference")
		}
		http.Redirect(w, r, destination.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(original.Close)

	p := Provider{BaseURL: original.URL, Token: "test-key"}
	for _, ref := range []plugin.FlagRef{
		{Flag: "checkout", Environment: "7"},
		{Flag: "42", Environment: "key/7"},
		{Flag: "042", Environment: "7"},
		{Flag: "0", Environment: "7"},
		{Flag: "42", Environment: "+7"},
		{Flag: "42", Environment: "7"},
	} {
		if _, err := p.InspectFlag(t.Context(), ref); err == nil {
			t.Fatalf("unexpected success for %+v", ref)
		}
	}
}
