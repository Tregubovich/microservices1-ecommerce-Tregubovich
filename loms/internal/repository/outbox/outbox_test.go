package outbox

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	mock "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/outbox/mocks"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/outbox/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func newRepo(ctrl *gomock.Controller) (*postgresOutboxRepository, *mock.MockQuerier) {
	q := mock.NewMockQuerier(ctrl)
	repo := &postgresOutboxRepository{
		queries: q,
	}
	return repo, q
}

func TestPostgresOutboxRepositorySendMessageSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		SendOutboxMessage(gomock.Any(), sqlc.SendOutboxMessageParams{
			IdempotencyKey: "key-1",
			Data:           []byte("hello"),
			Kind:           int32(entity.KindNotification),
		}).
		Return(nil)

	err := repo.SendMessage(context.Background(), "key-1", entity.KindNotification, []byte("hello"))

	require.NoError(t, err)
}

func TestPostgresOutboxRepositorySendMessageError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		SendOutboxMessage(gomock.Any(), gomock.Any()).
		Return(errors.New("db error"))

	err := repo.SendMessage(context.Background(), "key-1", entity.KindNotification, []byte("x"))

	require.Error(t, err)
	require.Contains(t, err.Error(), "send outbox message")
}

func TestPostgresOutboxRepositoryGetMessagesSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	inProgress := 5 * time.Second

	q.EXPECT().
		GetOutboxMessages(gomock.Any(), sqlc.GetOutboxMessagesParams{
			InProgressTtl: pgtype.Interval{
				Microseconds: inProgress.Microseconds(),
				Valid:        true,
			},
			BatchSize: 10,
		}).
		Return([]sqlc.GetOutboxMessagesRow{
			{
				IdempotencyKey: "k1",
				Data:           []byte("d1"),
				Kind:           int32(entity.KindNotification),
			},
			{
				IdempotencyKey: "k2",
				Data:           []byte("d2"),
				Kind:           int32(entity.KindNotification),
			},
		}, nil)

	res, err := repo.GetMessages(context.Background(), 10, inProgress)

	require.NoError(t, err)
	require.Len(t, res, 2)

	require.Equal(t, "k1", res[0].IdempotencyKey)
	require.Equal(t, []byte("d1"), res[0].Data)
}

func TestPostgresOutboxRepositoryGetMessagesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	q.EXPECT().
		GetOutboxMessages(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("db error"))

	res, err := repo.GetMessages(context.Background(), 10, time.Second)

	require.Nil(t, res)
	require.Error(t, err)
	require.Contains(t, err.Error(), "get outbox messages")
}

func TestPostgresOutboxRepositoryMarkAsProcessedEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, _ := newRepo(ctrl)

	err := repo.MarkAsProcessed(context.Background(), nil)
	require.NoError(t, err)
}

func TestPostgresOutboxRepositoryMarkAsProcessedSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	keys := []string{"k1", "k2"}

	q.EXPECT().
		MarkOutboxMessagesAsProcessed(gomock.Any(), keys).
		Return(nil)

	err := repo.MarkAsProcessed(context.Background(), keys)

	require.NoError(t, err)
}

func TestPostgresOutboxRepositoryMarkAsProcessedError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	keys := []string{"k1"}

	q.EXPECT().
		MarkOutboxMessagesAsProcessed(gomock.Any(), keys).
		Return(errors.New("db error"))

	err := repo.MarkAsProcessed(context.Background(), keys)

	require.Error(t, err)
	require.Contains(t, err.Error(), "mark outbox messages as processed")
}

func TestPostgresOutboxRepositoryMarkAsRetryableEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, _ := newRepo(ctrl)

	err := repo.MarkAsRetryable(context.Background(), nil)
	require.NoError(t, err)
}

func TestPostgresOutboxRepositoryMarkAsRetryableSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	keys := []string{"k1", "k2"}

	q.EXPECT().
		MarkOutboxMessagesAsRetryable(gomock.Any(), keys).
		Return(nil)

	err := repo.MarkAsRetryable(context.Background(), keys)

	require.NoError(t, err)
}

func TestPostgresOutboxRepositoryMarkAsRetryableError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo, q := newRepo(ctrl)

	keys := []string{"k1"}

	q.EXPECT().
		MarkOutboxMessagesAsRetryable(gomock.Any(), keys).
		Return(errors.New("db error"))

	err := repo.MarkAsRetryable(context.Background(), keys)

	require.Error(t, err)
	require.Contains(t, err.Error(), "mark outbox messages as retryable")
}
