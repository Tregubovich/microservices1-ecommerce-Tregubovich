package app

import (
	"context"
	"fmt"
	"net"
	"os/signal"
	"syscall"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/adapter"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller"
	notificationssrv "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller/notifications"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/usecase"
	notificationsgrpc "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"go.uber.org/zap"
)

func Run(logger *zap.Logger, cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	sender := adapter.NewSender(cfg)
	notificationsService := notifications.NewNotificationService(cfg, sender)
	notificationsServer := notificationssrv.NewNotificationsServer(notificationsService)
	ctrl := controller.New(notificationsServer)

	group := errgroup.Group{}
	group.Go(func() error {
		return runGrpc(logger, cfg, ctrl)
	})

	<-ctx.Done()
	err := group.Wait()
	if err != nil {
		logger.Error("can't run notification service", zap.Error(err))
	}
}

func runGrpc(logger *zap.Logger, cfg *config.Config, ctrl *controller.API) error {
	port := ":" + cfg.GRPC.Port
	lis, err := net.Listen("tcp", port)

	if err != nil {
		return fmt.Errorf("can not open tcp socket: %w", err)
	}

	s := grpc.NewServer()
	reflection.Register(s)

	notificationsgrpc.RegisterNotificationsServer(s, ctrl)

	logger.Info("grpc server listening at port", zap.String("port", port))

	if err = s.Serve(lis); err != nil {
		return fmt.Errorf("grpc server listen error: %w", err)
	}
	return nil
}
