package links

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestStoreIntegration runs against a disposable PostgreSQL database with the
// Prisma schema migrated. It is skipped unless TEST_DATABASE_URL is set.
//
// Example:
//
//	TEST_DATABASE_URL=postgresql://user:pass@127.0.0.1:5432/test go test ./internal/links
func TestStoreIntegration(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	// t.Cleanup runs in LIFO order, so register pool.Close first and the data
	// cleanup second; the data cleanup must run before the pool is closed.
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test database: %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	user1 := "go-it-u1-" + suffix
	user2 := "go-it-u2-" + suffix
	userIDs := []string{user1, user2}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		statements := []string{
			`DELETE FROM "Log" WHERE "linkId" IN (SELECT id FROM "Link" WHERE "userId" = ANY($1::text[]))`,
			`DELETE FROM "Link" WHERE "userId" = ANY($1::text[])`,
			`DELETE FROM "User" WHERE id = ANY($1::text[])`,
		}
		for _, statement := range statements {
			if _, err := pool.Exec(cleanupCtx, statement, userIDs); err != nil {
				t.Errorf("cleanup test data: %v", err)
			}
		}
	})

	for i, id := range userIDs {
		if _, err := pool.Exec(ctx, `INSERT INTO "User" (id, "refId") VALUES ($1, $2)`, id, fmt.Sprintf("go-it-ref-%d-%s", i, suffix)); err != nil {
			t.Fatalf("insert test user: %v", err)
		}
	}

	store := NewStore(pool)
	hash := "$argon2id$v=19$m=65536,t=3,p=4$c2FsdHNhbHRzYWx0c2FsdA$" + strings.Repeat("A", 43)
	expiresAt := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

	link1, err := store.Create(ctx, CreateParams{
		UserID:       user1,
		URL:          "https://example.com/one",
		Slug:         "go-it-" + suffix,
		PasswordHash: &hash,
		ExpiresAt:    &expiresAt,
	})
	if err != nil {
		t.Fatalf("create link1: %v", err)
	}
	if link1.UserID != user1 || !link1.HasPassword || link1.ExpiresAt == nil || !link1.ExpiresAt.Equal(expiresAt) {
		t.Fatalf("unexpected created link: %+v", link1)
	}

	auto, err := store.Create(ctx, CreateParams{UserID: user1, URL: "https://example.com/auto"})
	if err != nil {
		t.Fatalf("create auto-slug link: %v", err)
	}
	if !regexp.MustCompile(`^[A-Za-z0-9]{8}$`).MatchString(auto.Slug) {
		t.Fatalf("unexpected generated slug %q", auto.Slug)
	}
	if auto.HasPassword || auto.ExpiresAt != nil {
		t.Fatalf("unexpected auto link defaults: %+v", auto)
	}

	if _, err := store.Create(ctx, CreateParams{UserID: user1, URL: "https://example.com/dup", Slug: link1.Slug}); !errors.Is(err, ErrSlugTaken) {
		t.Fatalf("expected ErrSlugTaken, got %v", err)
	}
	if _, err := store.Create(ctx, CreateParams{UserID: "missing-" + suffix, URL: "https://example.com"}); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}

	user2Link, err := store.Create(ctx, CreateParams{UserID: user2, URL: "https://example.com/two", Slug: "go-it-u2-" + suffix})
	if err != nil {
		t.Fatalf("create user2 link: %v", err)
	}

	items, total, err := store.List(ctx, user1, 1, 0)
	if err != nil {
		t.Fatalf("list links: %v", err)
	}
	if len(items) != 1 || total < 2 {
		t.Fatalf("unexpected list result: len=%d total=%d", len(items), total)
	}
	if _, err := store.Get(ctx, user2, link1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected cross-user Get to return ErrNotFound, got %v", err)
	}
	if err := store.Delete(ctx, user2, link1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected cross-user Delete to return ErrNotFound, got %v", err)
	}

	updatedURL := "https://example.com/updated"
	updatedSlug := "go-it-updated-" + suffix
	updated, err := store.Update(ctx, user1, link1.ID, UpdateParams{
		URL:          Optional[string]{Set: true, Value: &updatedURL},
		Slug:         Optional[string]{Set: true, Value: &updatedSlug},
		PasswordHash: Optional[string]{Set: true, Value: nil},
		ExpiresAt:    Optional[time.Time]{Set: true, Value: nil},
	})
	if err != nil {
		t.Fatalf("update link: %v", err)
	}
	if updated.URL != updatedURL || updated.Slug != updatedSlug || updated.HasPassword || updated.ExpiresAt != nil {
		t.Fatalf("unexpected updated link: %+v", updated)
	}
	if _, err := store.Update(ctx, user1, auto.ID, UpdateParams{
		Slug: Optional[string]{Set: true, Value: &updatedSlug},
	}); !errors.Is(err, ErrSlugTaken) {
		t.Fatalf("expected ErrSlugTaken on update, got %v", err)
	}

	for i, ip := range []string{"127.0.0.1", "203.0.113.10"} {
		if _, err := pool.Exec(
			ctx,
			`INSERT INTO "Log" ("linkId", country, city, "ipAddress", "userAgent", "createdAt")
			 VALUES ($1, $2, $3, $4, 'UA', now() AT TIME ZONE 'UTC' - make_interval(secs => $5))`,
			link1.ID,
			[]any{nil, "SG"}[i],
			[]any{nil, "Singapore"}[i],
			ip,
			(float64(2 - i)),
		); err != nil {
			t.Fatalf("insert log: %v", err)
		}
	}

	logs, logTotal, err := store.ListLogs(ctx, user1, link1.ID, 1, 0)
	if err != nil {
		t.Fatalf("list logs: %v", err)
	}
	if logTotal != 2 || len(logs) != 1 || logs[0].Country == nil || *logs[0].Country != "SG" {
		t.Fatalf("unexpected logs result: total=%d items=%+v", logTotal, logs)
	}
	if _, _, err := store.ListLogs(ctx, user2, link1.ID, 10, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected cross-user ListLogs to return ErrNotFound, got %v", err)
	}

	if err := store.Delete(ctx, user1, link1.ID); err != nil {
		t.Fatalf("delete link: %v", err)
	}
	if err := store.Delete(ctx, user1, link1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got %v", err)
	}
	var remainingLogs int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM "Log" WHERE "linkId" = $1`, link1.ID).Scan(&remainingLogs); err != nil {
		t.Fatalf("count remaining logs: %v", err)
	}
	if remainingLogs != 0 {
		t.Fatalf("expected logs to be deleted with link, got %d", remainingLogs)
	}

	if err := store.Delete(ctx, user2, user2Link.ID); err != nil {
		t.Fatalf("delete user2 link: %v", err)
	}
	if err := store.Delete(ctx, user1, auto.ID); err != nil {
		t.Fatalf("delete auto link: %v", err)
	}
}
