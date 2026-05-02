package usecase

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	"github.com/stretchr/testify/require"
)

func testConfig(addr string) *config.Config {
	return &config.Config{
		Clients: struct {
			CallbackAddr string `env:"CALLBACK_ADDR" envDefault:""`
		}{
			CallbackAddr: addr,
		},
	}
}

func TestNotificationServiceSendSuccess(t *testing.T) {
	var got entity.CallbackPayload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := testConfig(srv.Listener.Addr().String())
	service := NewNotificationService(cfg)

	payload := &entity.CallbackPayload{
		UserID:  10,
		OrderID: 20,
		Status:  "paid",
	}

	err := service.Send(context.Background(), payload)

	require.NoError(t, err)
	require.Equal(t, payload.UserID, got.UserID)
	require.Equal(t, payload.OrderID, got.OrderID)
	require.Equal(t, payload.Status, got.Status)
}

func TestNotificationServiceSendBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	cfg := testConfig(srv.Listener.Addr().String())
	service := NewNotificationService(cfg)

	err := service.Send(context.Background(), &entity.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  "paid",
	})

	require.Error(t, err)
}

func TestNotificationServiceSendEmptyCallback(t *testing.T) {
	cfg := testConfig("   ") // whitespace → trimmed to empty
	service := NewNotificationService(cfg)

	err := service.Send(context.Background(), &entity.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  "paid",
	})

	require.NoError(t, err)
}

func TestNotificationServiceSendConnectionError(t *testing.T) {
	cfg := testConfig("127.0.0.1:0") // invalid port
	service := NewNotificationService(cfg)

	err := service.Send(context.Background(), &entity.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  "paid",
	})

	require.Error(t, err)
}
