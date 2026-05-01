package app

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	lomsclient "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/loms/grpc"
	productclient "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/product/grpc"
	stocksclient "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/stocks/grpc"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller/cart"
	repository "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/cart"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/transactor"
	usecase "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/cart"
	db "github.com/igoroutine-courses/microservices.ecommerce.cart/migrations"
	cartsrv "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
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
	}

	defer func() {
		lomsConnection.Close()
	}()

	lomsClient := lomsclient.NewLOMSClient(lomsConnection)
	productClient := productclient.NewProductClient(lomsConnection)
	stocksClient := stocksclient.NewStocksClient(lomsConnection)

	transactor := transactor.NewTransactor(dbPool)

	service := usecase.NewCartService(repo, stocksClient, productClient, lomsClient, transactor)
	server := cart.NewCartServer(service)

	api := controller.NewAPI(server)
	go runRest(ctx, logger, cfg)
	go runGrpc(logger, cfg, api)

	<-ctx.Done()
	time.Sleep(time.Second)
}

func runRest(ctx context.Context, logger *zap.Logger, cfg *config.Config) {
	mux := grpcruntime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	address := "localhost:" + cfg.GRPC.Port

	err := cartsrv.RegisterCartHandlerFromEndpoint(ctx, mux, address, opts)
	if err != nil {
		logger.Error("can not register grpc gateway", zap.Error(err))
		os.Exit(-1)
	}

	gatewayPort := ":" + cfg.GRPC.GatewayPort
	logger.Info("gateway listening at port", zap.String("port", gatewayPort))

	handler := corsHandler(mux)
	if err = http.ListenAndServe(gatewayPort, handler); err != nil {
		logger.Error("gateway listen error", zap.Error(err))
	}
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

	cartsrv.RegisterCartServer(s, ctrl.Server)

	logger.Info("grpc server listening at port", zap.String("port", port))

	if err = s.Serve(lis); err != nil {
		logger.Error("grpc server listen error", zap.Error(err))
	}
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
