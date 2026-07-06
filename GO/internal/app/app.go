package app

import (
	pb "GO_with_C++/internal/controller/grpc/proto"
	v1 "GO_with_C++/internal/controller/restapi/v1"
	"GO_with_C++/internal/repo"
	"GO_with_C++/internal/usecase/task"
	config "GO_with_C++/pkg/config"
	"GO_with_C++/pkg/httpserver"
	"GO_with_C++/pkg/logger"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	// "log/slog"
)

type servers struct {
	http *httpserver.Server
}

func (s *servers) startServers() {
	s.http.Start()
}

func (s *servers) waitForShutdown(l logger.Interface) {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	var err error

	select {
	case sig := <-interrupt:
		l.Info("app - Run - signal: %s", sig.String())
	case err = <-s.http.Notify():
		l.Error("app - Run - httpServer.Notify", "error", err)
		// case err = <-s.grpc.Notify():
		// 	l.Error(fmt.Errorf("app - Run - grpcServer.Notify: %w", err))
	}

	s.shutdownServers(l)
}

func (s *servers) shutdownServers(l logger.Interface) {
	if err := s.http.Shutdown(); err != nil {
		l.Error("app - Run - httpServer.Shutdown: %w", "error", err)
	}
}

type useCases struct {
	task *task.UseCase
}

func initUseCases(pg *sql.DB, grpc *pb.EngineServiceClient) useCases {
	taskRepo := repo.NewTaskRepo(pg)
	return useCases{
		task: task.New(taskRepo, grpc),
	}
}

func initServers(cfg *config.Config, uc useCases, l logger.Interface) servers {

	// client := pb.NewMyServiceClient(conn)

	// HTTP Server
	mux := http.NewServeMux()
	v1.NewRouter(mux, *uc.task, l)
	httpServer := httpserver.New(l, mux, cfg)
	// restapi.NewRouter(httpServer.App, *uc.task, cfg, l)

	return servers{
		// grpc: grpcServer,
		http: httpServer,
	}
}

func Run(cfg *config.Config) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	pg, err := sql.Open(cfg.DB.Type, cfg.DB.URL)
	if err != nil {
		logger.Error("app - Run - postgres.New", "error", err)
	}
	defer pg.Close()

	cc, err := grpc.NewClient("cpp-service:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err.Error())
	}
	gr := pb.NewEngineServiceClient(cc)
	uc := initUseCases(pg, &gr)

	s := initServers(cfg, uc, logger)
	s.startServers()
	s.waitForShutdown(logger)
}
