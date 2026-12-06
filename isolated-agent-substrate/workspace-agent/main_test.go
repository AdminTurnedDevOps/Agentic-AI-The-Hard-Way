package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeClaude stands in for the Anthropic API. It checks that the request
// carries only the placeholder key, then replies with stopReason and a
// thinking block followed by the answer text.
func fakeClaude(t *testing.T, stopReason, text string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
			t.Errorf("got %s %s, want POST /v1/messages", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("x-api-key") != "placeholder" || r.Header.Get("Authorization") != "" {
			t.Error("expected only the x-api-key placeholder for egress credential injection")
		}
		var req struct {
			Model    string `json:"model"`
			Messages []struct {
				Content []struct{ Text string } `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if req.Model != "claude-sonnet-5" {
			t.Errorf("model = %q, want claude-sonnet-5", req.Model)
		}
		if len(req.Messages) != 1 || len(req.Messages[0].Content) != 1 || req.Messages[0].Content[0].Text != "What is 2+2?" {
			t.Errorf("unexpected messages: %+v", req.Messages)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"msg_test","type":"message","role":"assistant","model":"claude-sonnet-5",
			"content":[{"type":"thinking","thinking":"","signature":"sig"},{"type":"text","text":%q}],
			"stop_reason":%q,"usage":{"input_tokens":10,"output_tokens":5}}`, text, stopReason)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// newTestServer builds a server the way main does, against a temp workspace.
func newTestServer(t *testing.T, dir, claudeURL string) *server {
	t.Helper()
	name := filepath.Join(t.TempDir(), "name")
	if err := os.WriteFile(name, []byte("schrodingers-cat\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WORKSPACE_DIR", dir)
	t.Setenv("ACTOR_NAME_FILE", name)
	t.Setenv("ANTHROPIC_BASE_URL", claudeURL)
	t.Setenv("ANTHROPIC_API_KEY", "ignored-test-key")
	t.Setenv("CLAUDE_MODEL", "")
	s, err := newServer()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func call(t *testing.T, h http.Handler, method, path, body string) (int, answer) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	var got answer
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	return rec.Code, got
}

func TestAnswerSurvivesRestart(t *testing.T) {
	claude := fakeClaude(t, "end_turn", "4")
	dir := t.TempDir()

	first := newTestServer(t, dir, claude.URL)
	if code, _ := call(t, first.routes(), "GET", "/answer", ""); code != http.StatusNotFound {
		t.Fatalf("GET /answer before any prompt = %d, want 404", code)
	}
	code, saved := call(t, first.routes(), "POST", "/prompt", `{"prompt": "What is 2+2?"}`)
	if code != http.StatusOK || saved.Answer != "4" || saved.Actor != "schrodingers-cat" || saved.SHA256 == "" {
		t.Fatalf("POST /prompt = %d %+v", code, saved)
	}
	if data, err := os.ReadFile(filepath.Join(dir, answerFile)); err != nil || string(data) != "4" {
		t.Fatalf("answer on disk = %q, %v", data, err)
	}

	// A resumed Actor starts a new process: nothing survives in memory.
	second := newTestServer(t, dir, claude.URL)
	code, reread := call(t, second.routes(), "GET", "/answer", "")
	if code != http.StatusOK || reread.Answer != saved.Answer || reread.SHA256 != saved.SHA256 {
		t.Fatalf("GET /answer after restart = %d %+v, want answer %q sha %s", code, reread, saved.Answer, saved.SHA256)
	}
}

// An Actor restored from its template's golden snapshot resumes the golden
// Actor's process, then Substrate rewrites the name file. The agent must
// report the current name, not the one it saw at startup.
func TestNameIsReadPerRequest(t *testing.T) {
	s := newTestServer(t, t.TempDir(), "http://127.0.0.1:1")
	if got := s.identity().Actor; got != "schrodingers-cat" {
		t.Fatalf("actor = %q, want schrodingers-cat", got)
	}
	if err := os.WriteFile(s.nameFile, []byte("another-actor\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := s.identity().Actor; got != "another-actor" {
		t.Errorf("actor after the name file changed = %q, want another-actor", got)
	}
}

func TestRejectsBadRequests(t *testing.T) {
	s := newTestServer(t, t.TempDir(), "http://127.0.0.1:1")
	for _, body := range []string{"", "not json", `{"prompt": "   "}`} {
		if code, _ := call(t, s.routes(), "POST", "/prompt", body); code != http.StatusBadRequest {
			t.Errorf("POST /prompt %q = %d, want 400", body, code)
		}
	}
}

func TestRefusalSavesNothing(t *testing.T) {
	claude := fakeClaude(t, "refusal", "")
	dir := t.TempDir()
	s := newTestServer(t, dir, claude.URL)
	if code, _ := call(t, s.routes(), "POST", "/prompt", `{"prompt": "What is 2+2?"}`); code != http.StatusBadGateway {
		t.Fatalf("POST /prompt on refusal = %d, want 502", code)
	}
	if _, err := os.Stat(filepath.Join(dir, answerFile)); !os.IsNotExist(err) {
		t.Errorf("answer file should not exist after a refusal: %v", err)
	}
}
