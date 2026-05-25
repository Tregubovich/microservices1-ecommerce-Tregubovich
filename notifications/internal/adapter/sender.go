package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
)

const (
	TIMEOUT = 5 * time.Millisecond
)

type Sender struct {
	cfg *config.Config
}

func NewSender(cfg *config.Config) *Sender {
	return &Sender{cfg: cfg}
}

func (s *Sender) Send(ctx context.Context, payload *port.CallbackPayload) error {
	callbackAddr := strings.TrimSpace(s.cfg.Clients.CallbackAddr)
	if callbackAddr == "" {
		return nil
	}
	if !strings.HasPrefix(callbackAddr, "http://") && !strings.HasPrefix(callbackAddr, "https://") {
		callbackAddr = "http://" + callbackAddr
	}

	c := &http.Client{Timeout: TIMEOUT}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, callbackAddr, bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("invalid status code: %d", resp.StatusCode)
	}
	return nil
}
