package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
)

//go:generate mockgen -source=notifications.go -destination=mocks/notification_mock.go -package=mocks
type notificationService struct {
	cfg *config.Config
}

func NewNotificationService(cfg *config.Config) *notificationService {
	return &notificationService{
		cfg: cfg,
	}
}

func (n *notificationService) Send(_ context.Context, payload *entity.CallbackPayload) error {
	callbackAddr := strings.TrimSpace(n.cfg.Clients.CallbackAddr)
	if callbackAddr == "" {
		return nil
	}
	c := &http.Client{Timeout: 2 * time.Second}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, "http://"+callbackAddr, bytes.NewReader(body))
	if err != nil {
		return err
	}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("invalid status code: %d", resp.StatusCode)
	}
	return nil
}
