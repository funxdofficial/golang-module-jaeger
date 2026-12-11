package tracing

import (
	"context"
	"testing"

	"github.com/funxdofficial/golang-module-jaeger/config"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestSpanFromContext_NoSpan(t *testing.T) {
	if _, ok := SpanFromContext(context.Background()); ok {
		t.Fatal("ok=true untuk ctx tanpa span")
	}
	if id := TraceIDFromContext(context.Background()); id != "" {
		t.Fatalf("trace id = %q, mau kosong", id)
	}
}

func TestSpanFromContext_AddsEventToActiveSpan(t *testing.T) {
	if err := Init(config.Config{ServiceName: "svc"}); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = Shutdown(context.Background()) }()
	exp := tracetest.NewInMemoryExporter()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSyncer(exp)))

	op := GetTracing().Operation(context.Background(),
		NewInteractionName("Repo Find"), NewInteractionTypeName("repositories"))
	ctx := op.Context()

	borrowed, ok := SpanFromContext(ctx)
	if !ok {
		t.Fatal("ok=false untuk ctx dengan span aktif")
	}
	borrowed.Error("Query", "gagal")
	borrowed.Finish() // tidak boleh mengakhiri span milik op
	if n := len(exp.GetSpans()); n != 0 {
		t.Fatalf("span sudah berakhir setelah Finish pada span pinjaman (%d span)", n)
	}
	traceID := TraceIDFromContext(ctx)
	op.Finish()

	spans := exp.GetSpans()
	if len(spans) != 1 {
		t.Fatalf("jumlah span = %d, mau 1", len(spans))
	}
	got := spans[0]
	if got.SpanContext.TraceID().String() != traceID {
		t.Fatalf("trace id %q != %q", traceID, got.SpanContext.TraceID())
	}
	if len(got.Events) != 1 {
		t.Fatalf("jumlah event = %d, mau 1", len(got.Events))
	}
	attrs := map[string]string{}
	for _, kv := range got.Events[0].Attributes {
		attrs[string(kv.Key)] = kv.Value.AsString()
	}
	for k, want := range map[string]string{
		"level_id": "Error", "scope": "Query", "message": "gagal",
		"interaction_name": "Repo Find",
	} {
		if attrs[k] != want {
			t.Errorf("event %s = %q, mau %q", k, attrs[k], want)
		}
	}
}

// Span yang sama dipakai banyak goroutine lewat ctx sambil di-Finish: bersih di bawah -race.
func TestSpanFromContext_Concurrent(t *testing.T) {
	if err := Init(config.Config{ServiceName: "svc"}); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = Shutdown(context.Background()) }()
	op := GetTracing().Operation(context.Background(),
		NewInteractionName("op"), NewInteractionTypeName("t"))
	ctx := op.Context()
	done := make(chan struct{})
	for g := 0; g < 8; g++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for i := 0; i < 200; i++ {
				op.Tag("k", "v")
				op.Info("s", "m")
				if s, ok := SpanFromContext(ctx); ok {
					s.Warning("s", "m")
				}
				if i == 100 {
					op.Finish()
				}
			}
		}()
	}
	for g := 0; g < 8; g++ {
		<-done
	}
}
