package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/LIH-Jr/shipboard/internal/store"
)

// Ingest receives every run we learn about.
type Ingest func(r store.Run)

// Verify checks GitHub's X-Hub-Signature-256 header against the body.
func Verify(secret, body []byte, header string) bool {
	sig, ok := strings.CutPrefix(header, "sha256=")
	if !ok || len(secret) == 0 {
		return false
	}
	got, err := hex.DecodeString(sig)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

// Webhook handles GitHub's workflow_run events. Unsigned or badly
// signed requests are refused before anything is parsed.
func Webhook(secret string, ingest Ingest) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, req.Body, 5<<20))
		if err != nil {
			http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
			return
		}
		if !Verify([]byte(secret), body, req.Header.Get("X-Hub-Signature-256")) {
			http.Error(w, "bad signature", http.StatusUnauthorized)
			return
		}

		switch req.Header.Get("X-GitHub-Event") {
		case "ping":
			w.WriteHeader(http.StatusOK)
		case "workflow_run":
			var evt struct {
				WorkflowRun apiRun `json:"workflow_run"`
			}
			if err := json.Unmarshal(body, &evt); err != nil || evt.WorkflowRun.ID == 0 {
				http.Error(w, "bad payload", http.StatusBadRequest)
				return
			}
			ingest(evt.WorkflowRun.toRun())
			w.WriteHeader(http.StatusAccepted)
		default:
			slog.Debug("ignored event", "event", req.Header.Get("X-GitHub-Event"))
			w.WriteHeader(http.StatusNoContent)
		}
	})
}
