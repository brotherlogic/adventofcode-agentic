// Command solver runs the Go Super Solver gRPC service and Controller
// registration/heartbeat loop.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/internal/version"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"github.com/brotherlogic/adventofcode-agentic/solver/heartbeat"
	_ "github.com/brotherlogic/adventofcode-agentic/solver/puzzles"
	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
	"github.com/brotherlogic/adventofcode-agentic/solver/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	defaultGRPCAddr          = ":50052"
	defaultControllerAddr    = "controller:50051"
	defaultHeartbeatInterval = 30 * time.Second
	defaultSolveTimeout      = 60 * time.Second
	defaultMaxMsgBytes       = 16 << 20 // 16777216 bytes (16 MiB)
	maxRegisterRPCTimeout    = 10 * time.Second
)

func main() {
	grpcAddr := flag.String("grpc-addr", defaultGRPCAddr, "gRPC listen address for SolverService")
	controllerAddr := flag.String("controller-addr", defaultControllerAddr, "gRPC target address of the ControllerService")
	heartbeatInterval := flag.Duration("heartbeat-interval", defaultHeartbeatInterval, "Interval between RegisterSolver heartbeats")
	solveTimeout := flag.Duration("solve-timeout", defaultSolveTimeout, "Default per-solve execution timeout")
	maxMsgBytes := flag.Int("max-msg-bytes", defaultMaxMsgBytes, "Maximum gRPC send/receive message size in bytes")
	flag.Parse()

	if *maxMsgBytes <= 0 {
		*maxMsgBytes = defaultMaxMsgBytes
	}

	lis, err := net.Listen("tcp", *grpcAddr)
	if err != nil {
		slog.Error("failed to listen for gRPC", "addr", *grpcAddr, "error", err)
		os.Exit(1)
	}

	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(*maxMsgBytes),
		grpc.MaxSendMsgSize(*maxMsgBytes),
	)
	reg := registry.Default()
	pb.RegisterSolverServiceServer(grpcServer, server.New(reg, *solveTimeout))

	conn, err := grpc.NewClient(
		*controllerAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(*maxMsgBytes),
			grpc.MaxCallSendMsgSize(*maxMsgBytes),
		),
	)
	if err != nil {
		slog.Error("failed to initialize controller gRPC client", "addr", *controllerAddr, "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := conn.Close(); closeErr != nil {
			slog.Warn("error closing controller gRPC client", "error", closeErr)
		}
	}()

	ctrlClient := pb.NewControllerServiceClient(conn)
	rpcTimeout := maxRegisterRPCTimeout
	if *heartbeatInterval > 0 && *heartbeatInterval < rpcTimeout {
		rpcTimeout = *heartbeatInterval
	}

	registerFn := func(ctx context.Context, req *pb.RegisterSolverRequest) error {
		callCtx, cancel := context.WithTimeout(ctx, rpcTimeout)
		defer cancel()
		_, err := ctrlClient.RegisterSolver(callCtx, req)
		return err
	}

	caps := toProtoCapabilities(reg.Capabilities())
	buildVer := version.Get()

	sigCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	hbCtx, cancelHB := context.WithCancel(sigCtx)
	defer cancelHB()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		heartbeat.Run(hbCtx, registerFn, buildVer, caps, *heartbeatInterval)
	}()

	serveErrCh := make(chan error, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		slog.Info("starting super solver gRPC server",
			"grpc_addr", lis.Addr().String(),
			"controller_addr", *controllerAddr,
			"build_version", buildVer,
			"capabilities_count", len(caps),
		)
		serveErrCh <- grpcServer.Serve(lis)
	}()

	exitCode := 0
	select {
	case <-sigCtx.Done():
		slog.Info("shutdown signal received, stopping super solver")
	case err := <-serveErrCh:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			slog.Error("gRPC server exited unexpectedly", "error", err)
			exitCode = 1
		}
	}

	cancelHB()
	grpcServer.GracefulStop()
	wg.Wait()

	if exitCode != 0 {
		os.Exit(exitCode)
	}
}

func toProtoCapabilities(keys []registry.Key) []*pb.PuzzleKey {
	caps := make([]*pb.PuzzleKey, 0, len(keys))
	for _, k := range keys {
		caps = append(caps, &pb.PuzzleKey{
			Year: k.Year,
			Day:  k.Day,
			Part: k.Part,
		})
	}
	return caps
}
