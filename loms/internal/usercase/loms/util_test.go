package loms

import (
	"context"
	"testing"

	lomsMocks "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usercase/loms/mocks"
	"go.uber.org/mock/gomock"
)

type Mocks struct {
	orderRepository    *lomsMocks.MockorderRepository
	stocksRepository   *lomsMocks.MockstocksRepository
	transactor         *lomsMocks.Mocktransactor
	outboxRepository   *lomsMocks.MockoutboxRepository
	notificationClient *lomsMocks.MocknotificationClient
}

func createLOMSService(t *testing.T) (*lomsService, *Mocks) {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	orderRepositoryMock := lomsMocks.NewMockorderRepository(ctrl)
	stocksRepositoryMock := lomsMocks.NewMockstocksRepository(ctrl)
	transactorMock := lomsMocks.NewMocktransactor(ctrl)
	outboxRepositoryMock := lomsMocks.NewMockoutboxRepository(ctrl)
	notificationClientMock := lomsMocks.NewMocknotificationClient(ctrl)

	mocks := &Mocks{
		orderRepository:    orderRepositoryMock,
		stocksRepository:   stocksRepositoryMock,
		transactor:         transactorMock,
		outboxRepository:   outboxRepositoryMock,
		notificationClient: notificationClientMock,
	}

	mocks.transactor.EXPECT().
		WithTx(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, f func(ctx context.Context) error) error {
			return f(ctx)
		}).
		AnyTimes()

	service := NewLomsService(
		orderRepositoryMock,
		stocksRepositoryMock,
		transactorMock,
		outboxRepositoryMock,
		notificationClientMock,
	)

	return service, mocks
}
