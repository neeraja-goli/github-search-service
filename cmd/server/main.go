package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	. "github.com/neeraja-goli/github-search-service/gen/github"

	. "github.com/neeraja-goli/github-search-service/service/github"

	auth "github.com/neeraja-goli/github-search-service/service/interceptor"
	"google.golang.org/grpc"
)

func main() {

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	defer listener.Close()
	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(auth.AuthInterceptor))

	svc, err := NewSearchServer()
	if err != nil {
		log.Fatalf("Failed to initialize server %v", err)
		return
	}

	RegisterGithubSearchServiceServer(grpcServer, svc)

	go func() {
		log.Println("gRPC server started on :50051")
		if err := grpcServer.Serve(listener); err != nil {
			log.Fatalf("serve failed: %v", err)
		}
	}()

	<-ctx.Done()

	log.Println("starting graceful shutdown...")

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer shutdownCancel()

	done := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		log.Println("server shut down gracefully")
	case <-shutdownCtx.Done():
		log.Println("graceful shutdown timed out, forcing stop")
		grpcServer.Stop()
	}
}
