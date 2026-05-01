package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

type notificationsServer struct {
	cfg *config.Config
}

func NewNotificationsServer(cfg *config.Config) *notificationsServer {
	return &notificationsServer{
		cfg: cfg,
	}
}

type callbackPayload struct {
	UserID  int64  `json:"user_id"`
	OrderID int64  `json:"order_id"`
	Status  string `json:"status"`
}

func (n *notificationsServer) SendNotification(_ context.Context, request *notifications.SendNotificationRequest) (*emptypb.Empty, error) {
	callbackAddr := strings.TrimSpace(n.cfg.Clients.CallbackAddr)
	if callbackAddr == "" {
		return &emptypb.Empty{}, nil
	}

	c := &http.Client{Timeout: 2 * time.Second}

	body, err := json.Marshal(&callbackPayload{
		UserID:  request.GetUserId(),
		OrderID: request.GetOrderId(),
		Status:  string(request.GetStatus()),
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, "http://"+callbackAddr, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("invalid status code: %d", resp.StatusCode)
	}
	return &emptypb.Empty{}, nil
}
