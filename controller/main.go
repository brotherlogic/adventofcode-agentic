// Command controller runs the Unified Controller gRPC and HTTP metrics/health servers.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"github.com/brotherlogic/adventofcode-agentic/controller/server"
	"github.com/brotherlogic/adventofcode-agentic/controller/solverclient"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

type config struct {
	grpcAddr           string
	metricsAddr        string
	solverAddr         string
	stalenessThreshold time.Duration
	solveTimeout       time.Duration
	maxMsgBytes        int
}

func parseConfig(args []string) (config, error) {
	fs := flag.NewFlagSet("controller", flag.ContinueOnError)
	var cfg config
	fs.StringVar(&cfg.grpcAddr, "grpc-addr", ":50051", "gRPC listen address")
	fs.StringVar(&cfg.metricsAddr, "metrics-addr", ":8081", "HTTP metrics and healthz listen address")
	fs.StringVar(&cfg.solverAddr, "solver-addr", "solver:50052", "Super Solver gRPC address")
	fs.DurationVar(&cfg.stalenessThreshold, "staleness-threshold", state.DefaultStalenessThreshold, "Super Solver heartbeat staleness threshold")
	fs.DurationVar(&cfg.solveTimeout, "solve-timeout", server.DefaultSolveTimeout, "Default timeout applied to SolvePuzzle RPCs")
	fs.IntVar(&cfg.maxMsgBytes, "max-msg-bytes", solverclient.DefaultMaxMsgSize, "Maximum gRPC message size in bytes")

	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	if strings.TrimSpace(cfg.grpcAddr) == "" {
		return config{}, errors.New("--grpc-addr must not be empty")
	}
	if strings.TrimSpace(cfg.metricsAddr) == "" {
		return config{}, errors.New("--metrics-addr must not be empty")
	}
	if strings.TrimSpace(cfg.solverAddr) == "" {
		return config{}, errors.New("--solver-addr must not be empty")
	}
	if cfg.stalenessThreshold <= 0 {
		return config{}, errors.New("--staleness-threshold must be positive")
	}
	if cfg.solveTimeout <= 0 {
		return config{}, errors.New("--solve-timeout must be positive")
	}
	if cfg.maxMsgBytes <= 0 {
		return config{}, errors.New("--max-msg-bytes must be positive")
	}
	return cfg, nil
}

func run(ctx context.Context, cfg config, onReady func(grpcAddr, metricsAddr string)) error {
	tracker := state.NewTracker(cfg.stalenessThreshold, nil)

	solverClient, err := solverclient.NewGRPCClient(cfg.solverAddr, solverclient.WithMaxMsgSize(cfg.maxMsgBytes))
	if err != nil {
		return fmt.Errorf("creating solver client: %w", err)
	}
	defer func() {
		if closeErr := solverClient.Close(); closeErr != nil {
			log.Printf("error closing solver client: %v", closeErr)
		}
	}()

	grpcLis, err := net.Listen("tcp", cfg.grpcAddr)
	if err != nil {
		return fmt.Errorf("listening on gRPC addr %q: %w", cfg.grpcAddr, err)
	}
	httpLis, err := net.Listen("tcp", cfg.metricsAddr)
	if err != nil {
		_ = grpcLis.Close()
		return fmt.Errorf("listening on metrics addr %q: %w", cfg.metricsAddr, err)
	}

	grpcSrv := grpc.NewServer(
		grpc.MaxRecvMsgSize(cfg.maxMsgBytes),
		grpc.MaxSendMsgSize(cfg.maxMsgBytes),
	)
	pb.RegisterControllerServiceServer(grpcSrv, server.New(tracker, solverClient, cfg.solveTimeout))

	httpSrv := &http.Server{
		Handler:           server.NewHTTPHandler(tracker, version.Get()),
		ReadHeaderTimeout: 5 * time.Second,
	}

	if onReady != nil {
		onReady(grpcLis.Addr().String(), httpLis.Addr().String())
	}

	serveErrCh := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		if err := grpcSrv.Serve(grpcLis); err != nil {
			serveErrCh <- fmt.Errorf("gRPC server: %w", err)
		}
	}()

	go func() {
		defer wg.Done()
		if err := httpSrv.Serve(httpLis); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErrCh <- fmt.Errorf("HTTP server: %w", err)
		}
	}()

	var runErr error
	select {
	case <-ctx.Done():
	case runErr = <-serveErrCh:
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var shutdownWG sync.WaitGroup
	shutdownWG.Add(2)

	go func() {
		defer shutdownWG.Done()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP server graceful shutdown error: %v", err)
			_ = httpSrv.Close()
		}
	}()

	go func() {
		defer shutdownWG.Done()
		stopped := make(chan struct{})
		go func() {
			grpcSrv.GracefulStop()
			close(stopped)
		}()
		select {
		case <-stopped:
		case <-shutdownCtx.Done():
			grpcSrv.Stop()
			<-stopped
		}
	}()

	shutdownWG.Wait()
	wg.Wait()
	close(serveErrCh)
	if runErr == nil {
		for err := range serveErrCh {
			if err != nil {
				runErr = err
				break
			}
		}
	}
	return runErr
}

func main() {
	cfg, err := parseConfig(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		log.Fatalf("invalid flags: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	onReady := func(grpcAddr, metricsAddr string) {
		log.Printf("controller starting (version=%s, grpc=%s, metrics=%s, solver=%s)",
			version.Get(), grpcAddr, metricsAddr, cfg.solverAddr)
	}
	if err := run(ctx, cfg, onReady); err != nil {
		log.Fatalf("controller exited with error: %v", err)
	}
}
