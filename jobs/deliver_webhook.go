package jobs

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/tracing"

	"app/actions"
	"app/models"
)

const maxWebhookResponseBytes = 2048

type DeliverWebhook struct {
	WebhookID int64          `json:"webhook_id"`
	Event     string         `json:"event"`
	Payload   map[string]any `json:"payload"`
}

func (j DeliverWebhook) Handle(ctx context.Context) error {
	ctx, span := tracing.Start(ctx, "webhook.deliver", "webhook.id", j.WebhookID, "webhook.event", j.Event)
	defer span.End()

	webhook, err := model.Find[models.Webhook](ctx, j.WebhookID)
	if err != nil {
		if db.IsNotFound(err) {
			return nil
		}
		return err
	}

	if !webhook.Active && j.Event != "webhook.ping" {
		return nil
	}

	envelope := map[string]any{
		"event":      j.Event,
		"project_id": webhook.ProjectID,
		"timestamp":  date.Now(ctx).UTC().Format(time.RFC3339),
		"data":       j.Payload,
	}
	bodyBytes, err := json.Marshal(envelope)
	if err != nil {
		return err
	}

	mac := hmac.New(sha256.New, []byte(webhook.Secret))
	mac.Write(bodyBytes)
	signature := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	started := time.Now()
	resp, sendErr := httpclient.RedactURL().
		Timeout(10*time.Second).
		Headers(map[string]string{
			"Content-Type":          "application/json",
			"User-Agent":            "Largo-Webhooks/1.0",
			"X-Largo-Event":         j.Event,
			"X-Largo-Webhook-ID":    strconv.FormatInt(webhook.ID, 10),
			"X-Largo-Signature-256": signature,
		}).
		Body(bodyBytes, "application/json").
		Post(ctx, webhook.URL)
	durationMs := int(time.Since(started).Milliseconds())

	delivery := models.WebhookDelivery{
		WebhookID:      webhook.ID,
		Event:          j.Event,
		DurationMs:     durationMs,
		RequestPayload: string(bodyBytes),
	}

	if sendErr != nil {
		msg := truncateString(sendErr.Error(), 500)
		delivery.ErrorMessage = &msg
		delivery.Success = false
	} else {
		code := resp.Status
		delivery.StatusCode = &code
		delivery.Success = resp.Successful()
		text := truncateString(resp.Text(), maxWebhookResponseBytes)
		if text != "" {
			delivery.ResponseBody = &text
		}
		if !delivery.Success {
			msg := fmt.Sprintf("Endpoint returned HTTP %d", code)
			delivery.ErrorMessage = &msg
		}
	}

	if err := model.Create(ctx, &delivery); err != nil {
		return err
	}

	projectID := webhook.ProjectID
	return actions.BroadcastTaskSync(ctx, webhook.UserID, &projectID, "webhook", "delivered")
}

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
