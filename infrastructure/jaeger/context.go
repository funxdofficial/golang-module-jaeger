package jaeger

import (
	"context"

	"github.com/funxdofficial/golang-module-jaeger/domain"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// borrowedSpan membungkus span yang sedang aktif di ctx. Span itu milik pemanggil
// Operation() (atau instrumentasi OTel lain), jadi Finish di sini tidak mengakhirinya.
type borrowedSpan struct {
	*span
}

func (b *borrowedSpan) Finish() {}

// SpanFromContext mengembalikan span aktif di ctx sebagai domain.Span, untuk menambah
// log/tag tanpa membuka span baru. ok=false bila ctx tidak membawa span yang merekam
// (tidak ada span, tracer no-op, atau trace tidak ter-sampling).
func SpanFromContext(ctx context.Context) (domain.Span, bool) {
	if ctx == nil {
		return nil, false
	}
	otelSpan := trace.SpanFromContext(ctx)
	if !otelSpan.IsRecording() {
		return nil, false
	}
	s := &span{otelSpan: otelSpan, ctx: ctx}
	// Hanya nama yang dibaca kembali: Name() dikunci oleh SDK. Attributes() mengembalikan
	// slice internal yang diubah di tempat oleh goroutine lain (data race), jadi
	// interaction_type_name kosong untuk span pinjaman.
	if ro, ok := otelSpan.(sdktrace.ReadOnlySpan); ok {
		s.interactionName = ro.Name()
	}
	return &borrowedSpan{span: s}, true
}

// TraceIDFromContext mengembalikan trace ID (32 hex) dari ctx, atau "" bila tidak ada.
// Tetap terisi walau trace tidak ter-sampling, supaya log tetap bisa dikorelasikan.
func TraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	sc := trace.SpanContextFromContext(ctx)
	if !sc.HasTraceID() {
		return ""
	}
	return sc.TraceID().String()
}
