package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os/signal"
	"syscall"

	grpcruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	lomsclient "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/loms/grpc"
	productclient "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/product/grpc"
	stocksclient "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/stocks/grpc"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller/cart"
	repository "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/cart"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/transactor"
	cartusecase "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/cart"
	itemusecase "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/item"
	db "github.com/igoroutine-courses/microservices.ecommerce.cart/migrations"
	cartsrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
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

	repo := repository.NewPostgresCartRepository(dbPool)

	lomsConnection, err := grpc.NewClient(
		cfg.Clients.LOMSGrpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		logger.Fatal("Failed to create loms grpc connection", zap.Error(err))
		return
	}

	defer lomsConnection.Close()

	lomsClient := lomsclient.NewLOMSClient(lomsConnection)
	productClient := productclient.NewProductClient(lomsConnection)
	stocksClient := stocksclient.NewStocksClient(lomsConnection)

	transactor := transactor.NewTransactor(logger, dbPool)

	itemService := itemusecase.NewItemService(repo, stocksClient, productClient)
	cartService := cartusecase.NewCartService(repo, lomsClient, transactor)
	server := cart.NewCartServer(itemService, cartService)

	api := controller.NewAPI(server)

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

	err := cartsrv.RegisterCartHandlerFromEndpoint(ctx, mux, address, opts)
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

	cartsrv.RegisterCartServer(s, ctrl.Server)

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
