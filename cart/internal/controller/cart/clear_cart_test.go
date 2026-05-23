package cart

import (
	"context"
	"errors"
	"testing"

	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestClearCartSuccess(t *testing.T) {
	server, _, cartService := setup(t)

	req := &cartv1.ClearCartRequest{
		UserId: 1,
	}

	cartService.EXPECT().
		ClearCart(gomock.Any(), int64(1)).
		Return(nil).
		Times(1)

	resp, err := server.ClearCart(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestClearCartInternalError(t *testing.T) {
	server, _, cartService := setup(t)

	req := &cartv1.ClearCartRequest{
		UserId: 1,
	}

	cartService.EXPECT().
		ClearCart(gomock.Any(), int64(1)).
		Return(errors.New("db error")).
		Times(1)

	resp, err := server.ClearCart(context.Background(), req)
	require.Nil(t, resp)

	st, _ := status.FromError(err)
	require.Equal(t, codes.Internal, st.Code())
}
