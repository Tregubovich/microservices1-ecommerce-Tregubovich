package adapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
	"github.com/stretchr/testify/require"
)

func TestSenderSend(t *testing.T) {
	var receivedMethod string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedMethod = r.Method
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{}
	cfg.Clients.CallbackAddr = server.URL

	sender := NewSender(cfg)

	err := sender.Send(context.Background(), &port.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  port.StatusPaid,
	})

	require.NoError(t, err)
	require.Equal(t, http.MethodPost, receivedMethod)
}

func TestSenderSendEmptyAddress(t *testing.T) {
	cfg := &config.Config{}
	cfg.Clients.CallbackAddr = ""

	sender := NewSender(cfg)

	err := sender.Send(context.Background(), &port.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  port.StatusPaid,
	})

	require.NoError(t, err)
}

func TestSenderSendInvalidStatusCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	cfg := &config.Config{}
	cfg.Clients.CallbackAddr = server.URL

	sender := NewSender(cfg)

	err := sender.Send(context.Background(), &port.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  port.StatusPaid,
	})

	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid status code")
}

func TestSenderSendInvalidURL(t *testing.T) {
	cfg := &config.Config{}
	cfg.Clients.CallbackAddr = "://invalid-url"

	sender := NewSender(cfg)

	err := sender.Send(context.Background(), &port.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  port.StatusPaid,
	})

	require.Error(t, err)
}

func TestSenderSendCanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{}
	cfg.Clients.CallbackAddr = server.URL

	sender := NewSender(cfg)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := sender.Send(ctx, &port.CallbackPayload{
		UserID:  1,
		OrderID: 2,
		Status:  port.StatusPaid,
	})

	require.Error(t, err)
}
