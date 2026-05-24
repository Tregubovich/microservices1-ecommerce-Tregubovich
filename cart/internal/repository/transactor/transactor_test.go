package repository

import (
	"context"
	"errors"
	"testing"

	transactorMocks "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/transactor/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestWithTx(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	db := transactorMocks.NewMockDB(ctrl)
	tx := transactorMocks.NewMockTx(ctrl)

	db.EXPECT().
		Begin(gomock.Any()).
		Return(tx, nil).
		Times(1)

	tx.EXPECT().
		Commit(gomock.Any()).
		Return(nil).
		Times(1)

	tr := &transactorImpl{
		logger: zap.NewNop(),
		db:     db,
	}

	err := tr.WithTx(context.Background(), func(ctx context.Context) error {
		extractedTx, err := ExtractTx(ctx)
		require.NoError(t, err)
		require.Equal(t, tx, extractedTx)

		return nil
	})

	require.NoError(t, err)
}

func TestWithTxFunctionError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	db := transactorMocks.NewMockDB(ctrl)
	tx := transactorMocks.NewMockTx(ctrl)

	expectedErr := errors.New("function error")

	db.EXPECT().
		Begin(gomock.Any()).
		Return(tx, nil).
		Times(1)

	tx.EXPECT().
		Rollback(gomock.Any()).
		Return(nil).
		Times(1)

	tr := &transactorImpl{
		logger: zap.NewNop(),
		db:     db,
	}

	err := tr.WithTx(context.Background(), func(ctx context.Context) error {
		return expectedErr
	})

	require.Error(t, err)
	require.ErrorIs(t, err, expectedErr)
	require.Contains(t, err.Error(), "execute in tx")
}

func TestWithTxBeginError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	db := transactorMocks.NewMockDB(ctrl)

	expectedErr := errors.New("begin error")

	db.EXPECT().
		Begin(gomock.Any()).
		Return(nil, expectedErr).
		Times(1)

	tr := &transactorImpl{
		logger: zap.NewNop(),
		db:     db,
	}

	err := tr.WithTx(context.Background(), func(ctx context.Context) error {
		return nil
	})

	require.Error(t, err)
	require.ErrorIs(t, err, expectedErr)
	require.Contains(t, err.Error(), "begin tx")
}

func TestWithTxCommitError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	db := transactorMocks.NewMockDB(ctrl)
	tx := transactorMocks.NewMockTx(ctrl)

	expectedErr := errors.New("commit error")

	db.EXPECT().
		Begin(gomock.Any()).
		Return(tx, nil).
		Times(1)

	tx.EXPECT().
		Commit(gomock.Any()).
		Return(expectedErr).
		Times(1)

	tr := &transactorImpl{
		logger: zap.NewNop(),
		db:     db,
	}

	err := tr.WithTx(context.Background(), func(ctx context.Context) error {
		return nil
	})

	require.Error(t, err)
	require.ErrorIs(t, err, expectedErr)
	require.Contains(t, err.Error(), "commit tx")
}

func TestWithTxNested(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	db := transactorMocks.NewMockDB(ctrl)
	tx := transactorMocks.NewMockTx(ctrl)

	tr := &transactorImpl{
		logger: zap.NewNop(),
		db:     db,
	}

	ctx := injectTx(context.Background(), tx)

	err := tr.WithTx(ctx, func(ctx context.Context) error {
		extractedTx, err := ExtractTx(ctx)
		require.NoError(t, err)
		require.Equal(t, tx, extractedTx)

		return nil
	})

	require.NoError(t, err)
}

func TestExtractTxNotFound(t *testing.T) {
	_, err := ExtractTx(context.Background())

	require.ErrorIs(t, err, ErrTxNotFound)
}
