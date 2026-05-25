package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os/signal"
	"syscall"

	notificationskafka "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/adapter/notifications/kafka"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/loms"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/product"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/stocks"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/outbox"
	orderrepository "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/order"
	outboxrepository "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/outbox"
	productrepository "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/product"
	stocksrepository "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/stocks"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/transactor"
	lomsusecase "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/loms"
	productusecase "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/product"
	stocksusecase "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usecase/stocks"
	db "github.com/igoroutine-courses/microservices.ecommerce.loms/migrations"
	lomssrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	productsrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	stockssrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/reflection"

	grpcruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func Run(logger *zap.Logger, cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	dbPool, err := pgxpool.New(ctx, cfg.ConstructPostgresURL())

	if err != nil {
		logger.Error("can not create pgxpool", zap.Error(err))
		return
	}

	defer dbPool.Close()

	if err = db.SetupPostgres(dbPool, logger); err != nil {
		logger.Error("can not setup postgres", zap.Error(err))
		return
	}

	lomsRepo := orderrepository.NewPostgresOrderRepository(dbPool)
	productRepo := productrepository.NewPostgresProductRepository(dbPool)
	stocksRepo := stocksrepository.NewPostgresStocksRepository(dbPool)
	outboxRepo := outboxrepository.NewPostgresOutboxRepository(dbPool)

	transactor := transactor.NewTransactor(logger, dbPool)

	kafkaBrokers := cfg.KafkaBrokerAddrs()

	if len(kafkaBrokers) == 0 {
		logger.Fatal("no kafka brokers configured (KAFKA_BROKERS)")
	}

	notificationPublisher := notificationskafka.NewPublisher(kafkaBrokers, cfg.Kafka.Topic)

	defer func() {
		if err := notificationPublisher.Close(); err != nil {
			logger.Error("close kafka notifications publisher", zap.Error(err))
		}
	}()

	lomsService := lomsusecase.NewLomsService(lomsRepo, stocksRepo, transactor, outboxRepo, notificationPublisher)
	productService := productusecase.NewProductService(productRepo, transactor)
	stocksService := stocksusecase.NewStocksService(stocksRepo, productRepo, transactor)

	lomsServer := loms.NewLomsServer(lomsService)
	productServer := product.NewProductServer(productService)
	stocksServer := stocks.NewStocksServer(stocksService)

	api := controller.New(lomsServer, productServer, stocksServer)

	globalOutboxHandler := func(kind entity.Kind) (outbox.KindHandler, error) {
		switch kind {
		case entity.KindNotification:
			return lomsService.NotificationHandler, nil
		default:
			return nil, errors.New("unsupported outboxCore kind")
		}
	}

	outboxCore := outbox.New(logger, outboxRepo, globalOutboxHandler, cfg, transactor)

	outboxCore.Start(
		ctx,
		cfg.Outbox.Workers,
		cfg.Outbox.BatchSize,
		cfg.Outbox.FetchPeriod,
		cfg.Outbox.TTL,
	)

	group := errgroup.Group{}
	group.Go(func() error {
		return runRest(ctx, logger, cfg)
	})
	group.Go(func() error {
		return runGrpc(logger, cfg, api)
	})

	<-ctx.Done()
	err = group.Wait()
	if err != nil {
		logger.Error("can't run service cart", zap.Error(err))
	}
}

func runRest(ctx context.Context, logger *zap.Logger, cfg *config.Config) error {
	mux := grpcruntime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	address := net.JoinHostPort(cfg.GRPC.Addr, cfg.GRPC.Port)

	err := lomssrv.RegisterLomsHandlerFromEndpoint(ctx, mux, address, opts)
	if err != nil {
		return fmt.Errorf("can not register grpc gateway: %w", err)
	}

	err = productsrv.RegisterProductServiceHandlerFromEndpoint(ctx, mux, address, opts)
	if err != nil {
		return fmt.Errorf("can not register grpc gateway: %w", err)
	}

	err = stockssrv.RegisterStocksHandlerFromEndpoint(ctx, mux, address, opts)
	if err != nil {
		return fmt.Errorf("can not register grpc gateway: %w", err)
	}

	gatewayPort := ":" + cfg.GRPC.GatewayPort
	logger.Info("gateway listening at port", zap.String("port", gatewayPort))

	handler := corsHandler(mux)
	if err = http.ListenAndServe(gatewayPort, handler); err != nil {
		return fmt.Errorf("gateway listen error: %w", err)
	}
	return nil
}

func runGrpc(logger *zap.Logger, cfg *config.Config, ctrl *controller.API) error {
	port := ":" + cfg.GRPC.Port
	lis, err := net.Listen("tcp", port)

	if err != nil {
		return fmt.Errorf("can not open tcp socket: %w", err)
	}

	s := grpc.NewServer()
	reflection.Register(s)

	lomssrv.RegisterLomsServer(s, ctrl.LomsServer)
	productsrv.RegisterProductServiceServer(s, ctrl.ProductsServer)
	stockssrv.RegisterStocksServer(s, ctrl.StocksServer)

	logger.Info("grpc server listening at port", zap.String("port", port))

	if err = s.Serve(lis); err != nil {
		return fmt.Errorf("grpc server listen error: %w", err)
	}
	return nil
}

func corsHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "http://localhost:5173"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")
		w.Header().Set("Access-Control-Max-Age", "86400")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
