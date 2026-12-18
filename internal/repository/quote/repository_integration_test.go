package quote_test

import (
	"context"
	"testing"
	"time"

	"github.com/DanilaBorz/Plata_Go/internal/domain"
	quoterepository "github.com/DanilaBorz/Plata_Go/internal/repository/quote"
	"github.com/DanilaBorz/Plata_Go/pkg/testdb"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepositoryEnqueueAndFindByID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	dsn, teardown, err := testdb.SetupTestDatabase(ctx)
	if err != nil {
		t.Skipf("PostgreSQL test container is unavailable: %v", err)
	}
	defer teardown()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	defer pool.Close()

	repository := quoterepository.NewRepository(pool)
	pair := domain.CurrencyPair{Base: domain.EUR, Quote: domain.MXN}
	id := uuid.NewString()
	created, replayed, err := repository.Enqueue(ctx, id, pair, "request-1")
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if replayed || created.ID != id || created.Status != domain.StatusQueued {
		t.Fatalf("unexpected created update: %+v", created)
	}

	found, err := repository.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("find by ID: %v", err)
	}
	if found.Pair != pair {
		t.Fatalf("pair = %s, want %s", found.Pair, pair)
	}
}
