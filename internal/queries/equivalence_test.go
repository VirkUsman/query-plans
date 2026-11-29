package queries_test

import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/usmanvirk/query-plans/internal/queries"
)

func fetch(t testing.TB, pool *pgxpool.Pool, q string, args []any) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), q, args...)
	if err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprint(vals...))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestFastQueriesReturnWhatTheSlowOnesDo. A plan assertion says the fast
// query is cheap, and says nothing about whether it still answers the same
// question. Both run for real here, over the fixture, and the rows are
// compared, so a rewrite that got fast by getting wrong fails.
func TestFastQueriesReturnWhatTheSlowOnesDo(t *testing.T) {
	pool := db(t)
	withIndexes(t, pool)

	for _, p := range queries.All() {
		t.Run(p.Name, func(t *testing.T) {
			fastArgs := p.FastArgs
			if p.Name == "deep pagination" {
				// The shipped cursor is an arbitrary stand-in. Take the real
				// one: the row just before the page OFFSET lands on.
				var at time.Time
				var id int64
				err := pool.QueryRow(context.Background(), `SELECT created_at, id FROM listings
					ORDER BY created_at DESC, id DESC OFFSET 9999 LIMIT 1`).Scan(&at, &id)
				if err != nil {
					t.Fatal(err)
				}
				fastArgs = []any{at, id}
			}
			slow := fetch(t, pool, p.Slow, p.SlowArgs)
			fast := fetch(t, pool, p.Fast, fastArgs)
			if len(slow) == 0 {
				t.Fatal("the slow query returned nothing, so the comparison checks nothing")
			}
			// The query text fixes the order for the paginated and browse
			// queries, so compare in order. The grouped one has no ORDER
			// BY, so compare as sets.
			if p.Name == "events per listing" {
				sort.Strings(slow)
				sort.Strings(fast)
			}
			if len(slow) != len(fast) {
				t.Fatalf("%d rows before, %d after", len(slow), len(fast))
			}
			for i := range slow {
				if slow[i] != fast[i] {
					t.Fatalf("row %d differs:\n before %s\n after  %s", i, slow[i], fast[i])
				}
			}
		})
	}
}
