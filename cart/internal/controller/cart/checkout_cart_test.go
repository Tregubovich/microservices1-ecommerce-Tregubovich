package cart

import (
	"context"
	"errors"
	"testing"

	xerrors "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/errors"
	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCheckoutCartSuccess(t *testing.T) {
	server, service := setup(t)

	req := &cartv1.CheckoutCartRequest{
		UserId: 1,
	}

	service.EXPECT().
		CheckoutCart(gomock.Any(), int64(1)).
		Return(int64(100), nil).
		Times(1)

	resp, err := server.CheckoutCart(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, int64(100), resp.OrderId)
}

func TestCheckoutCartInsufficientStock(t *testing.T) {
	server, service := setup(t)

	req := &cartv1.CheckoutCartRequest{
		UserId: 1,
	}

	service.EXPECT().
		CheckoutCart(gomock.Any(), gomock.Any()).
		Return(int64(0), xerrors.ErrInsufficientStock).
		Times(1)

	resp, err := server.CheckoutCart(context.Background(), req)
	require.Nil(t, resp)

	st, _ := status.FromError(err)
	require.Equal(t, codes.FailedPrecondition, st.Code())
}

func TestCheckoutCartInternalError(t *testing.T) {
	server, service := setup(t)

	req := &cartv1.CheckoutCartRequest{
		UserId: 1,
	}

	service.EXPECT().
		CheckoutCart(gomock.Any(), gomock.Any()).
		Return(int64(0), errors.New("db error")).
		Times(1)

	resp, err := server.CheckoutCart(context.Background(), req)
	require.Nil(t, resp)

	st, _ := status.FromError(err)
	require.Equal(t, codes.Internal, st.Code())
}
