// Command workspace-agent is the lab's agent. POST /prompt asks Claude a
// question and saves the answer to the Actor's CSI volume. GET /answer reads
// the saved answer back from the volume, so after the Actor moves to a new
// Worker the lab can show the answer survived.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// answerFile is the file on the volume that holds Claude's latest answer.
const answerFile = "answer.md"

type server struct {
	dir      string // the CSI volume's mount path
	nameFile string // holds the Actor's name; see actorName
	claude   anthropic.Client
	model    anthropic.Model
}

// identity says who served a request. The uid and gid show the volume was
// written by a non-root process.
type identity struct {
	Actor string `json:"actor"`
	UID   int    `json:"uid"`
	GID   int    `json:"gid"`
}

type answer struct {
	identity
	Path   string `json:"path"`
	Answer string `json:"answer"`
	SHA256 string `json:"sha256"`
}

// actorName reads the Actor's name on every call. Substrate rewrites the file
// on each run and restore, while a memory snapshot restores this process as
// it was: an Actor restored from its template's golden snapshot would
// otherwise report the name the golden Actor had when it started.
func (s *server) actorName() string {
	name, err := os.ReadFile(s.nameFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(name))
}

func (s *server) identity() identity {
	return identity{Actor: s.actorName(), UID: os.Getuid(), GID: os.Getgid()}
}

func (s *server) answerPath() string { return filepath.Join(s.dir, answerFile) }

func send(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func sendError(w http.ResponseWriter, code int, message string) {
	send(w, code, map[string]string{"error": message})
}

func (s *server) ready(w http.ResponseWriter, _ *http.Request) {
	send(w, http.StatusOK, s.identity())
}

// ask sends one prompt to Claude and returns the text of its reply.
func (s *server) ask(ctx context.Context, prompt string) (string, error) {
	resp, err := s.claude.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     s.model,
		MaxTokens: 16000,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(prompt))},
	})
	if err != nil {
		return "", fmt.Errorf("calling Claude: %w", err)
	}
	if resp.StopReason == anthropic.StopReasonRefusal {
		return "", errors.New("Claude declined the prompt")
	}
	if resp.StopReason != anthropic.StopReasonEndTurn {
		return "", fmt.Errorf("Claude stopped before finishing (%s)", resp.StopReason)
	}
	var text strings.Builder
	for _, block := range resp.Content {
		if b, ok := block.AsAny().(anthropic.TextBlock); ok {
			text.WriteString(b.Text)
		}
	}
	if text.Len() == 0 {
		return "", errors.New("Claude returned no text")
	}
	return text.String(), nil
}

// save writes the answer to the volume. Writing a temporary file and renaming
// it means a reader never sees a half-written answer.
func (s *server) save(text string) error {
	tmp, err := os.CreateTemp(s.dir, ".answer-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(text); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.answerPath())
}

// load reads the saved answer from the volume.
func (s *server) load() (answer, error) {
	data, err := os.ReadFile(s.answerPath())
	if err != nil {
		return answer{}, err
	}
	sum := sha256.Sum256(data)
	return answer{
		identity: s.identity(),
		Path:     s.answerPath(),
		Answer:   string(data),
		SHA256:   hex.EncodeToString(sum[:]),
	}, nil
}

func (s *server) prompt(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Prompt string `json:"prompt"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&req); err != nil || strings.TrimSpace(req.Prompt) == "" {
		sendError(w, http.StatusBadRequest, `send JSON like {"prompt": "your question"}`)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	text, err := s.ask(ctx, req.Prompt)
	if err != nil {
		log.Printf("%s: %v", s.actorName(), err)
		sendError(w, http.StatusBadGateway, err.Error())
		return
	}
	if err := s.save(text); err != nil {
		log.Printf("%s: saving the answer: %v", s.actorName(), err)
		sendError(w, http.StatusInternalServerError, "could not write the answer to the volume")
		return
	}
	saved, err := s.load()
	if err != nil {
		log.Printf("%s: reading the answer back: %v", s.actorName(), err)
		sendError(w, http.StatusInternalServerError, "could not read the answer back from the volume")
		return
	}
	send(w, http.StatusOK, saved)
}

func (s *server) answer(w http.ResponseWriter, _ *http.Request) {
	saved, err := s.load()
	if errors.Is(err, os.ErrNotExist) {
		sendError(w, http.StatusNotFound, "no answer saved yet; POST /prompt first")
		return
	}
	if err != nil {
		log.Printf("%s: reading the answer: %v", s.actorName(), err)
		sendError(w, http.StatusInternalServerError, "could not read the answer from the volume")
		return
	}
	send(w, http.StatusOK, saved)
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func newClaudeClient() anthropic.Client {
	// The real API key never enters the Actor. Substrate's egress gateway
	// replaces this placeholder with the key from a Kubernetes Secret.
	options := []option.RequestOption{
		option.WithoutEnvironmentDefaults(),
		option.WithHeader("x-api-key", "placeholder"),
	}
	if baseURL := os.Getenv("ANTHROPIC_BASE_URL"); baseURL != "" {
		options = append(options, option.WithBaseURL(baseURL))
	}
	return anthropic.NewClient(options...)
}

func newServer() (*server, error) {
	dir, err := filepath.EvalSymlinks(envOr("WORKSPACE_DIR", "/workspace"))
	if err != nil {
		return nil, fmt.Errorf("finding the workspace: %w", err)
	}
	nameFile := envOr("ACTOR_NAME_FILE", "/run/ate-lab/name")
	if _, err := os.Stat(nameFile); err != nil {
		return nil, fmt.Errorf("finding the Actor name: %w", err)
	}
	return &server{
		dir:      dir,
		nameFile: nameFile,
		claude:   newClaudeClient(),
		model:    anthropic.Model(envOr("CLAUDE_MODEL", string(anthropic.ModelClaudeSonnet5))),
	}, nil
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("POST /prompt", s.prompt)
	mux.HandleFunc("GET /answer", s.answer)
	return mux
}

func main() {
	s, err := newServer()
	if err != nil {
		log.Fatal(err)
	}
	httpServer := &http.Server{
		Addr:              ":" + envOr("PORT", "8080"),
		Handler:           s.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(httpServer.ListenAndServe())
}
