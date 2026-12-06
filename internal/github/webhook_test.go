package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LIH-Jr/shipboard/internal/store"
)

const payload = `{"action":"completed","workflow_run":{"id":42,"name":"Deploy","head_branch":"main",
"status":"completed","conclusion":"success","run_started_at":"2026-12-01T09:00:00Z","updated_at":"2026-12-01T09:04:00Z",
"repository":{"full_name":"o/app"},"head_commit":{"message":"Ship it\n\nlong body","timestamp":"2026-12-01T08:50:00Z"}}}`

func sign(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func send(t *testing.T, sig, event string) (int, []store.Run) {
	t.Helper()
	var got []store.Run
	h := Webhook("s3cret", func(r store.Run) { got = append(got, r) })
	req := httptest.NewRequest(http.MethodPost, "/webhooks/github", strings.NewReader(payload))
	req.Header.Set("X-Hub-Signature-256", sig)
	req.Header.Set("X-GitHub-Event", event)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, got
}

func TestWebhookAcceptsSignedRun(t *testing.T) {
	code, got := send(t, sign("s3cret", payload), "workflow_run")
	if code != http.StatusAccepted || len(got) != 1 {
		t.Fatalf("code %d, runs %d", code, len(got))
	}
	r := got[0]
	if r.Repo != "o/app" || r.Conclusion != "success" || r.Message != "Ship it" || r.CommitAt.IsZero() {
		t.Errorf("run = %+v", r)
	}
}

func TestWebhookRejectsBadSignature(t *testing.T) {
	for _, sig := range []string{"", "sha256=00", sign("wrong", payload), "sha1=abc"} {
		if code, got := send(t, sig, "workflow_run"); code != http.StatusUnauthorized || len(got) != 0 {
			t.Errorf("sig %q: code %d, runs %d", sig, code, len(got))
		}
	}
}

func TestWebhookIgnoresOtherEvents(t *testing.T) {
	if code, got := send(t, sign("s3cret", payload), "push"); code != http.StatusNoContent || len(got) != 0 {
		t.Errorf("code %d, runs %d", code, len(got))
	}
}

func TestVerifyNeedsSecret(t *testing.T) {
	if Verify(nil, []byte(payload), sign("", payload)) {
		t.Error("an empty secret must never verify")
	}
}
