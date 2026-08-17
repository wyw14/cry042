package tests

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wyw14/cry042/internal/domain"
	"github.com/wyw14/cry042/internal/repository"
	"os"
	"testing"
	"time"
)

func TestTemplateRoundTrip(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	id := "integration-" + time.Now().Format("150405.000000")
	want := domain.Template{ID: id, Version: 1, Name: "integration", Published: true, EditableFields: map[string]bool{"text": true}}
	if err = repo.SaveTemplate(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Template(ctx, id, 1)
	if err != nil || got.Name != want.Name {
		t.Fatalf("got=%#v err=%v", got, err)
	}
}
