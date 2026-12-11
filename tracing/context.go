package tracing

import (
	"context"

	"github.com/funxdofficial/golang-module-jaeger/domain"
	"github.com/funxdofficial/golang-module-jaeger/infrastructure/jaeger"
)

// SpanFromContext mengembalikan span yang sedang aktif di ctx, untuk menambah log/tag
// dari layer yang hanya menerima ctx. Finish pada span ini tidak melakukan apa-apa:
// span tetap diakhiri oleh pemanggil Operation().
//
//	if span, ok := tracing.SpanFromContext(ctx); ok {
//	    span.Error("Repository", "query gagal")
//	}
func SpanFromContext(ctx context.Context) (domain.Span, bool) {
	return jaeger.SpanFromContext(ctx)
}

// TraceIDFromContext mengembalikan trace ID dari ctx, atau "" bila ctx tidak membawa trace.
func TraceIDFromContext(ctx context.Context) string {
	return jaeger.TraceIDFromContext(ctx)
}
