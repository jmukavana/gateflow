package jobs

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
	"app/services/gateway"
)

type DeliverWebhook struct {
	DeliveryID    int64
	AllowLoopback bool
}

func (j DeliverWebhook) Handle(ctx context.Context) error {
	delivery, err := model.Find[models.WebhookDelivery](ctx, j.DeliveryID)
	if err != nil {
		return err
	}
	endpoint, err := model.Find[models.WebhookEndpoint](ctx, delivery.WebhookEndpointID)
	if err != nil {
		return err
	}
	if !endpoint.IsEnabled {
		return nil
	}

	now := date.Now(ctx).UTC()
	sig := actions.SignWebhookPayload(endpoint.SecretEncrypted, now.Unix(), []byte(delivery.Payload))

	client := gateway.NewSafeHTTPClient(5*time.Second, j.AllowLoopback)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.URL, bytes.NewBufferString(delivery.Payload))
	if err != nil {
		return j.recordFailure(ctx, &delivery, 0, "", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GateFlow-Event", delivery.EventType)
	req.Header.Set("X-GateFlow-Delivery", delivery.UUID.String())
	req.Header.Set("X-GateFlow-Signature", sig)

	resp, err := client.Do(req)
	if err != nil {
		return j.recordFailure(ctx, &delivery, 0, "", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	respBody := string(bodyBytes)
	status := resp.StatusCode

	delivery.Attempts++
	delivery.HTTPStatus = &status
	delivery.ResponseBody = &respBody

	if status >= 200 && status < 300 {
		delivery.Status = "delivered"
		delivery.DeliveredAt = &now
		delivery.ErrorMessage = nil
		return model.Save(ctx, &delivery)
	}

	return j.recordFailure(ctx, &delivery, status, respBody, fmt.Errorf("webhook returned HTTP %d", status))
}

func (j DeliverWebhook) recordFailure(ctx context.Context, delivery *models.WebhookDelivery, status int, respBody string, cause error) error {
	delivery.Attempts++
	if status > 0 {
		delivery.HTTPStatus = &status
	}
	if respBody != "" {
		delivery.ResponseBody = &respBody
	}
	errMsg := cause.Error()
	delivery.ErrorMessage = &errMsg

	if delivery.Attempts >= 5 {
		delivery.Status = "failed"
		_ = model.Save(ctx, delivery)
		return cause
	}

	delay := gateway.RetryBackoff(delivery.Attempts) * 10
	nextRetry := date.Now(ctx).UTC().Add(delay)
	delivery.NextRetryAt = &nextRetry
	_ = model.Save(ctx, delivery)

	_, _ = queue.Delay(delay).Dispatch(ctx, DeliverWebhook{
		DeliveryID:    delivery.ID,
		AllowLoopback: j.AllowLoopback,
	})
	return nil
}
