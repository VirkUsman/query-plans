package queries_test

import (
	"context"
	"testing"

	"github.com/usmanvirk/query-plans/internal/queries"
)

// BenchmarkPairs runs each query for real, as the application would, and
// reports wall time per call including the round trip and row decoding.
// planbench reports the server's execution time instead; the two differ by
// the network hop and the client.
func BenchmarkPairs(b *testing.B) {
	pool := db(b)
	ctx := context.Background()
	for _, p := range queries.All() {
		b.Run(p.Name+"/before", func(b *testing.B) {
			if err := queries.DropIndexes(ctx, pool); err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				fetch(b, pool, p.Slow, p.SlowArgs)
			}
		})
		b.Run(p.Name+"/after", func(b *testing.B) {
			if err := queries.AddIndexes(ctx, pool); err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				fetch(b, pool, p.Fast, p.FastArgs)
			}
		})
	}
}
