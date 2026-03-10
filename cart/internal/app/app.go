package app

import (
	"context"
	"net/http"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller"
	"go.uber.org/zap"
)

func Run(logger *zap.Logger, cfg *config.Config) {
	// TODO
}

func runRest(ctx context.Context, logger *zap.Logger, cfg *config.Config) {
	// TODO:

	// handler := corsHandler(mux)
	// if err = http.ListenAndServe(gatewayPort, handler); err != nil {
	//	logger.Error("gateway listen error", zap.Error(err))
	// }
}

func runGrpc(logger *zap.Logger, cfg *config.Config, ctrl *controller.API) {
	// TODO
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
