package fibsync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// DefaultWebhookIntake is where Fibery takes webhooks for custom apps. A
// notification for an app is posted to DefaultWebhookIntake + "/" + its id.
const DefaultWebhookIntake = "https://webhooks-svc.fibery.io/apps"

// intakeAnswerLimit is how much of the intake's answer is kept in an error.
const intakeAnswerLimit = 256

// PostWebhook posts a notification to the webhook intake of a Fibery app,
// which starts a webhook delivery: Fibery calls the integration's
// WebhookPreProcess with the body, and then WebhookTransform for each
// workspace it names.
//
// It is for an integration that tells Fibery about changes itself. A
// provider's own deliveries are forwarded by IntegrationWithWebhookRelay
// instead.
//
// appID is the account's App, as Fibery sends it with every request that
// carries an account. baseURL is the intake, DefaultWebhookIntake when "".
// client is http.DefaultClient when nil. body is JSON.
//
// An answer other than 2xx is an *IntegrationError with the intake's status
// and the start of what it said. Fibery answers 2xx once pre-process has
// passed; the transform comes after, and its failure is not reported here.
func PostWebhook(ctx context.Context, client *http.Client, baseURL, appID string, body []byte) error {
	if appID == "" {
		return errors.New("fibsync: a webhook needs the app's id")
	}
	if baseURL == "" {
		baseURL = DefaultWebhookIntake
	}
	if client == nil {
		client = http.DefaultClient
	}
	target := strings.TrimRight(baseURL, "/") + "/" + url.PathEscape(appID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("fibsync: webhook intake: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("fibsync: webhook intake: %w", err)
	}
	defer res.Body.Close()
	said, _ := io.ReadAll(io.LimitReader(res.Body, intakeAnswerLimit))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return NewError(res.StatusCode, fmt.Sprintf("webhook intake answered %d: %s", res.StatusCode, strings.TrimSpace(string(said))))
	}
	return nil
}
