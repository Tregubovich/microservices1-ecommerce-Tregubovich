package cart

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type fakeListCartServer struct {
	ctx      context.Context
	sentResp *cartv1.ListCartResponse
	sendErr  error
}

func (f *fakeListCartServer) Context() context.Context { return f.ctx }

func (f *fakeListCartServer) Send(resp *cartv1.ListCartResponse) error {
	f.sentResp = resp
	return f.sendErr
}

func (f *fakeListCartServer) SetHeader(metadata.MD) error  { return nil }
func (f *fakeListCartServer) SendHeader(metadata.MD) error { return nil }
func (f *fakeListCartServer) SetTrailer(metadata.MD)       {}
func (f *fakeListCartServer) SendMsg(any) error            { return nil }
func (f *fakeListCartServer) RecvMsg(any) error            { return nil }

func TestListCartSuccess(t *testing.T) {
	server, _, cartService := setup(t)

	req := &cartv1.ListCartRequest{
		UserId: 1,
	}

	items := []*entity.Item{
		{Sku: 10, Amount: 2, Price: 100},
		{Sku: 20, Amount: 1, Price: 500},
	}

	cartService.EXPECT().
		ListCart(gomock.Any(), int64(1)).
		Return(items, nil).
		Times(1)

	stream := &fakeListCartServer{
		ctx: context.Background(),
	}

	err := server.ListCart(req, stream)
	require.NoError(t, err)

	require.NotNil(t, stream.sentResp)
	require.Equal(t, uint32(700), stream.sentResp.TotalPrice)
	require.Len(t, stream.sentResp.Items, 2)
}

func TestListCartEmptyCart(t *testing.T) {
	server, _, cartService := setup(t)

	req := &cartv1.ListCartRequest{
		UserId: 1,
	}

	cartService.EXPECT().
		ListCart(gomock.Any(), int64(1)).
		Return([]*entity.Item{}, nil).
		Times(1)

	stream := &fakeListCartServer{
		ctx: context.Background(),
	}

	err := server.ListCart(req, stream)
	require.NoError(t, err)
	require.Nil(t, stream.sentResp)
}

func TestListCartInternalError(t *testing.T) {
	server, _, cartService := setup(t)

	req := &cartv1.ListCartRequest{
		UserId: 1,
	}

	cartService.EXPECT().
		ListCart(gomock.Any(), int64(1)).
		Return(nil, errors.New("db error")).
		Times(1)

	stream := &fakeListCartServer{
		ctx: context.Background(),
	}

	err := server.ListCart(req, stream)
	require.Error(t, err)

	st, _ := status.FromError(err)
	require.Equal(t, codes.Internal, st.Code())
}
