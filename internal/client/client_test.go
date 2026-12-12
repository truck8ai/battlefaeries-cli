package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFlexIntUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "number", input: `12`, want: 12},
		{name: "string number", input: `"42"`, want: 42},
		{name: "null", input: `null`, want: 0},
		{name: "empty string", input: `""`, want: 0},
		{name: "invalid string", input: `"abc"`, wantErr: true},
		{name: "invalid type", input: `{}`, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got FlexInt
			err := json.Unmarshal([]byte(tc.input), &got)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %s, got nil (val=%d)", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %s: %v", tc.input, err)
			}
			if int(got) != tc.want {
				t.Fatalf("for %s: got %d, want %d", tc.input, got, tc.want)
			}
		})
	}
}

func TestFaerieSkillEffectivePower(t *testing.T) {
	var s1 FaerieSkill
	if err := json.Unmarshal([]byte(`{"name":"Fireball","base_value":45}`), &s1); err != nil {
		t.Fatal(err)
	}
	if s1.EffectivePower() != 45 {
		t.Fatalf("expected EffectivePower 45 from base_value, got %d", s1.EffectivePower())
	}

	var s2 FaerieSkill
	if err := json.Unmarshal([]byte(`{"name":"Legacy","power":30}`), &s2); err != nil {
		t.Fatal(err)
	}
	if s2.EffectivePower() != 30 {
		t.Fatalf("expected EffectivePower 30 from fallback power, got %d", s2.EffectivePower())
	}
}

func TestNewPublicWithoutLogin(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	var gotAuth string
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"guide":{"overview":{"goal":"win"}}}`))
	}))
	defer srv.Close()

	c := NewPublic()
	if c.BaseURL() != "https://battlefaeries.com" {
		t.Fatalf("expected default baseURL https://battlefaeries.com, got %q", c.BaseURL())
	}
	c.SetBaseURL(srv.URL + "/")
	if c.BaseURL() != srv.URL {
		t.Fatalf("expected trailing slash trimmed: got %q, want %q", c.BaseURL(), srv.URL)
	}

	if _, err := c.Get("/guide"); err != nil {
		t.Fatalf("public GET /guide failed: %v", err)
	}
	if gotPath != "/api/agent/guide" {
		t.Fatalf("expected /api/agent/guide, got %q", gotPath)
	}
	if gotAuth != "" {
		t.Fatalf("expected no Authorization header when not logged in, got %q", gotAuth)
	}
}
