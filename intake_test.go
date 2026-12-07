package fibsync

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPostWebhook(t *testing.T) {
	var gotPath, gotType, gotBody string
	status, answer := http.StatusOK, ""
	intake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotPath, gotType, gotBody = r.Method+" "+r.URL.EscapedPath(), r.Header.Get("Content-Type"), string(b)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	defer intake.Close()
	ctx := context.Background()

	t.Run("posts the body to the app's intake", func(t *testing.T) {
		if err := PostWebhook(ctx, intake.Client(), intake.URL+"/apps/", "app-1", []byte(`{"n":1}`)); err != nil {
			t.Fatal(err)
		}
		if gotPath != "POST /apps/app-1" || gotType != "application/json" || gotBody != `{"n":1}` {
			t.Errorf("got %q, %q, %q", gotPath, gotType, gotBody)
		}
	})

	t.Run("the app id can't change the path", func(t *testing.T) {
		if err := PostWebhook(ctx, intake.Client(), intake.URL+"/apps", "a/../b", []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
		if gotPath != "POST /apps/a%2F..%2Fb" {
			t.Errorf("path %q", gotPath)
		}
	})

	t.Run("a refusal is an IntegrationError with its status and message", func(t *testing.T) {
		status, answer = http.StatusNotFound, "App not found"
		defer func() { status, answer = http.StatusOK, "" }()
		err := PostWebhook(ctx, intake.Client(), intake.URL, "gone", []byte(`{}`))
		var ie *IntegrationError
		if !errors.As(err, &ie) || ie.Status != http.StatusNotFound || !strings.Contains(ie.Message, "App not found") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("a long answer is cut short", func(t *testing.T) {
		status, answer = http.StatusBadGateway, strings.Repeat("x", 5000)
		defer func() { status, answer = http.StatusOK, "" }()
		err := PostWebhook(ctx, intake.Client(), intake.URL, "app-1", []byte(`{}`))
		if err == nil || len(err.Error()) > 400 {
			t.Fatalf("err is %d long", len(err.Error()))
		}
	})

	t.Run("no app id is refused before anything is sent", func(t *testing.T) {
		gotPath = ""
		if err := PostWebhook(ctx, intake.Client(), intake.URL, "", []byte(`{}`)); err == nil || gotPath != "" {
			t.Fatalf("err = %v, sent %q", err, gotPath)
		}
	})

	t.Run("an intake that can't be reached is an error, not an IntegrationError", func(t *testing.T) {
		dead := httptest.NewServer(http.NotFoundHandler())
		dead.Close()
		err := PostWebhook(ctx, nil, dead.URL, "app-1", []byte(`{}`))
		var ie *IntegrationError
		if err == nil || errors.As(err, &ie) {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestDefaultWebhookIntake(t *testing.T) {
	if DefaultWebhookIntake != "https://webhooks-svc.fibery.io/apps" {
		t.Fatal(DefaultWebhookIntake)
	}
}
