package app

import (
	"context"
	"fmt"
	"net"
	"os/signal"
	"syscall"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/adapter"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	kafkaconsumer "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/consumer/kafka"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller"
	notifier "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/usecase"
	notificationsgrpc "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"go.uber.org/zap"
)

func Run(logger *zap.Logger, cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if len(cfg.KafkaBrokerAddrs()) == 0 {
		logger.Fatal("no kafka brokers configured (KAFKA_BROKERS)")
	}

	sender := adapter.NewSender(cfg)
	notifier := notifier.NewRestNotifier(cfg, sender)

	group := errgroup.Group{}
	group.Go(func() error {
		if err := kafkaconsumer.RunConsumer(ctx, logger, cfg, notifier); err != nil {
			return fmt.Errorf("kafka consumer stopped: %w", err)
		}
		return nil
	})

	<-ctx.Done()
	err := group.Wait()
	if err != nil {
		logger.Error("can't run notification service", zap.Error(err))
	}
}

//func Run(logger *zap.Logger, cfg *config.Config) {
//	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
//	defer cancel()
//
//	sender := adapter.NewSender(cfg)
//	notificationsService := notifications.NewRestNotifier(cfg, sender)
//	notificationsServer := notificationssrv.NewNotificationsServer(notificationsService)
//	ctrl := controller.New(notificationsServer)
//
//	group := errgroup.Group{}
//	group.Go(func() error {
//		return runGrpc(logger, cfg, ctrl)
//	})
//
//	<-ctx.Done()
//	err := group.Wait()
//	if err != nil {
//		logger.Error("can't run notification service", zap.Error(err))
//	}
//}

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
