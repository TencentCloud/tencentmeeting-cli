package log

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"time"
)

// CtxTraceIDKey is the key for trace ID in context.
const CtxTraceIDKey = "traceID"

// TraceID returns the trace id carried by ctx, or "" when ctx is nil or
// carries no (string) trace id.
//
// The request already ships this id to the backend (see the trace-id header set
// by the proxies), so both sides share one trace. Reading it from ctx removes
// the need to plumb the server-echoed trace id through every call site.
func TraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if id, ok := ctx.Value(CtxTraceIDKey).(string); ok {
		return id
	}
	return ""
}

// GenerateTraceID generates a 32-character trace ID.
// Format: 8-bit timestamp(hex) + 4-bit pid(hex) + 20-bit random(hex)
// Example: 6613a2f400050a3f1c9e2b4d7e8f1a2b
func GenerateTraceID() string {
	// 8-char hex timestamp (seconds)
	timestamp := fmt.Sprintf("%08x", time.Now().Unix())

	// 4-char hex process ID
	pid := fmt.Sprintf("%04x", os.Getpid()&0xffff)

	// 10-byte random = 20-char hex
	randBytes := make([]byte, 10)
	_, err := rand.Read(randBytes)
	if err != nil {
		// fallback: use nanosecond timestamp as random source
		nano := time.Now().UnixNano()
		for i := range randBytes {
			randBytes[i] = byte(nano >> (uint(i) * 8))
		}
	}
	random := hex.EncodeToString(randBytes)

	return timestamp + pid + random
}
