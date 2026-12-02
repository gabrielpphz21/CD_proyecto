package main

import (
	"crypto/tls"
	"crypto/x509"
	"events"
	"fmt"
	"kafkax"
	"net"
	"net/http"
	"os"
	"os/signal"
	pb "protoc/proto_gen"
	"syscall"
	"time"

	"context"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

var instanceID = "not known"

func loadClientTLSCredentials() (credentials.TransportCredentials, error) {
	pemServerCA, err := os.ReadFile("/etc/ssl/certs/grpc/ca.crt")
	if err != nil {
		return nil, err
	}
	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(pemServerCA) {
		return nil, fmt.Errorf("failed to add server CA certificate")
	}

	clientCert, err := tls.LoadX509KeyPair("/etc/ssl/certs/grpc/tls.crt", "/etc/ssl/certs/grpc/tls.key")
	if err != nil {
		return nil, err
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      certPool,
		ServerName:   "grpc-server-service", // Matches SAN in Server Cert
		MinVersion:   tls.VersionTLS13,
	}

	return credentials.NewTLS(config), nil
}

func main() {
	logger := zap.NewExample()
	defer logger.Sync()

	sugar := logger.Sugar()

	instanceID = getenv("INSTANCE_ID", "unknown")
	sugar_w := sugar.With("service", "back_rockets", "intanceID", instanceID)
	creds, err := loadClientTLSCredentials()
	if err != nil {
		sugar_w.Fatalw("Failed to load client TLS credentials", "error", err)
	}

	ctx := context.Background()
	tp, err := initTracer(ctx, instanceID)
	if err != nil {
		sugar_w.Fatalw("Failed to init tracer", "error", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = tp.Shutdown(shutdownCtx) // flushes pending spans
	}()

	//initialize tally scope
	scope, reporter, closer := TallyScope(instanceID)
	defer closer.Close()

	total_r := scope.Counter("total_requests")

	// Connect to Kubernetes internal DNS service address
	target := "grpc-server-service.default.svc.cluster.local:50051"

	sugar_w.Infow("Connecting to mtls server with mTLS...", "target", target)
	conn_mtls, err := grpc.NewClient(target, grpc.WithTransportCredentials(creds))
	if err != nil {
		sugar_w.Fatalw("Failed to connect with mTLS server", "error", err)
	}
	defer conn_mtls.Close()

	broker := getenv("KAFKA_BROKER", "localhost:9092")

	if err := kafkax.EnsureTopic(broker, events.TopicRocketsCreated, 3); err != nil {
		sugar_w.Fatalw("Failled to ensure Kafka topic", "error", err)
	}

	producer := kafkax.NewWriter([]string{broker}, events.TopicRocketsCreated)
	defer producer.Close()

	db_conn, err := conn()

	if err != nil {
		sugar_w.Fatalw("Unable to connect to Database", "error", err)
	}

	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", reporter.HTTPHandler())

		if err := http.ListenAndServe(":8080", mux); err != nil {
			sugar.Errorf("metrics server failed")
		}
	}()

	lis, err1 := net.Listen("tcp", ":9000")
	if err1 != nil {
		sugar_w.Fatalw("failed to listen port 9000", "error", err)
	}

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	pb.RegisterRocketServiceServer(grpcServer, &Server{conn: db_conn, producer: producer, sugar: sugar_w, ct_r: total_r})

	hs := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, hs)
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	reflection.Register(grpcServer)

	// Graceful shutdown: on SIGTERM/SIGINT (what `docker stop` sends),
	// deregister from Consul BEFORE the process actually exits, so
	// gateways stop getting routed to a backend that's already gone.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		<-sigCh
		sugar_w.Infow("shutting down")
		hs.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)

		stopped := make(chan struct{})
		go func() {
			grpcServer.GracefulStop()
			close(stopped)
		}()

		select {
		case <-stopped:
		case <-time.After(5 * time.Second):
			sugar_w.Infow("graceful stop timed out, forcing")
			grpcServer.Stop()
		}
	}()

	if err := grpcServer.Serve(lis); err != nil {
		sugar_w.Fatalf("GRPC server error", "error", err)
	}

}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
