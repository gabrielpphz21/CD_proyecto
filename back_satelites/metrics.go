package main

import (
	"context"
	"io"
	"time"

	"github.com/uber-go/tally/v4"
	tally_prom "github.com/uber-go/tally/v4/prometheus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

func TallyScope(instance_id string) (tally.Scope, tally_prom.Reporter, io.Closer) {
	reporter := tally_prom.NewReporter(tally_prom.Options{})
	tags := map[string]string{
		"service":     "back-rockets",
		"instance_id": instance_id,
	}
	reportEvery := time.Second

	scope, closer := tally.NewRootScope(tally.ScopeOptions{
		Tags:                   tags,
		CachedReporter:         reporter,
		Separator:              tally_prom.DefaultSeparator,
		OmitCardinalityMetrics: true,
	}, reportEvery)

	return scope, reporter, closer
}

func initTracer(ctx context.Context, instance_id string) (*sdktrace.TracerProvider, error) {
	endpoint := getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "jaeger-collector.default.svc.cluster.local:4317")

	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(endpoint),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName("back-rockets"),
			attribute.String("service.instance.id", instance_id),
		),
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tp, nil
}

func fetchUser(ctx context.Context, id int) {
	_, span := otel.Tracer("demo").Start(ctx, "fetch_user")
	defer span.End()

	span.SetAttributes(attribute.Int("user.id", id))
	time.Sleep(100 * time.Millisecond) // simulate a DB call
}

func handleRequest(ctx context.Context) {
	ctx, span := otel.Tracer("demo").Start(ctx, "handle_request")
	defer span.End()

	fetchUser(ctx, 42)

	_, child := otel.Tracer("demo").Start(ctx, "render_response")
	time.Sleep(50 * time.Millisecond)
	child.End()
}
