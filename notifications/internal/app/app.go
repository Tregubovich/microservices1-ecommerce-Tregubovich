package app

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller"
	notificationssrv "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/controller/notifications"
	notifications "github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/usecase"
	notificationsgrpc "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/notifications/api/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"go.uber.org/zap"
)

func Run(logger *zap.Logger, cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	notificationsService := notifications.NewNotificationService(cfg)
	notificationsServer := notificationssrv.NewNotificationsServer(notificationsService)
	ctrl := controller.New(notificationsServer)

	go runGrpc(logger, cfg, ctrl)

	<-ctx.Done()
	time.Sleep(time.Second)
}

func runGrpc(logger *zap.Logger, cfg *config.Config, ctrl *controller.API) {
	port := ":" + cfg.GRPC.Port
	lis, err := net.Listen("tcp", port)

	if err != nil {
		logger.Error("can not open tcp socket", zap.Error(err))
		os.Exit(-1)
	}

	s := grpc.NewServer()
	reflection.Register(s)

	notificationsgrpc.RegisterNotificationsServer(s, ctrl)

	logger.Info("grpc server listening at port", zap.String("port", port))

	if err = s.Serve(lis); err != nil {
		logger.Error("grpc server listen error", zap.Error(err))
	}
}
