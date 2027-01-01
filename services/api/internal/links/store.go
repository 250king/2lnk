package links

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	idLength                = 24
	generatedSlugLength     = 8
	generatedSlugAttempts   = 8
	slugAlphabet            = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	idAlphabet              = "abcdefghijklmnopqrstuvwxyz0123456789"
	linkColumns             = `id, "userId", url, slug, password IS NOT NULL, "expiresAt", "createdAt", "updatedAt"`
	logColumns              = `id, "linkId", country, city, "ipAddress", "userAgent", "clientType", "deviceType", os, browser, "createdAt"`
	uniqueViolationCode     = "23505"
	foreignKeyViolationCode = "23503"
)

var (
	ErrNotFound     = errors.New("link not found")
	ErrSlugTaken    = errors.New("slug already exists")
	ErrUserNotFound = errors.New("user not found")
)

type Optional[T any] struct {
	Set   bool
	Value *T
}

type Link struct {
	ID          string
	UserID      string
	URL         string
	Slug        string
	HasPassword bool
	ExpiresAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Log struct {
	ID         int64
	LinkID     string
	Country    *string
	City       *string
	IPAddress  string
	UserAgent  string
	ClientType *string
	DeviceType *string
	OS         *string
	Browser    *string
	CreatedAt  time.Time
}

type CreateParams struct {
	UserID       string
	URL          string
	Slug         string
	PasswordHash *string
	ExpiresAt    *time.Time
}

type UpdateParams struct {
	URL          Optional[string]
	Slug         Optional[string]
	PasswordHash Optional[string]
	ExpiresAt    Optional[time.Time]
}

type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanLink(row rowScanner) (Link, error) {
	var link Link
	err := row.Scan(
		&link.ID,
		&link.UserID,
		&link.URL,
		&link.Slug,
		&link.HasPassword,
		&link.ExpiresAt,
		&link.CreatedAt,
		&link.UpdatedAt,
	)
	return link, err
}

func scanLog(row rowScanner) (Log, error) {
	var log Log
	err := row.Scan(
		&log.ID,
		&log.LinkID,
		&log.Country,
		&log.City,
		&log.IPAddress,
		&log.UserAgent,
		&log.ClientType,
		&log.DeviceType,
		&log.OS,
		&log.Browser,
		&log.CreatedAt,
	)
	return log, err
}

func randomString(alphabet string, length int) (string, error) {
	result := make([]byte, length)
	max := big.NewInt(int64(len(alphabet)))
	for i := range result {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		result[i] = alphabet[n.Int64()]
	}
	return string(result), nil
}

func newID() (string, error) {
	id, err := randomString(idAlphabet, idLength)
	if err != nil {
		return "", fmt.Errorf("generate id: %w", err)
	}
	return id, nil
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return pgErr.Code == uniqueViolationCode && pgErr.ConstraintName == constraint
}

func isForeignKeyViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return pgErr.Code == foreignKeyViolationCode && pgErr.ConstraintName == constraint
}

func (s *Store) Create(ctx context.Context, params CreateParams) (Link, error) {
	id, err := newID()
	if err != nil {
		return Link{}, err
	}

	var expiresAt *time.Time
	if params.ExpiresAt != nil {
		t := params.ExpiresAt.UTC()
		expiresAt = &t
	}

	customSlug := strings.TrimSpace(params.Slug)
	attempts := 1
	if customSlug == "" {
		attempts = generatedSlugAttempts
	}

	for range attempts {
		slug := customSlug
		if slug == "" {
			slug, err = randomString(slugAlphabet, generatedSlugLength)
			if err != nil {
				return Link{}, fmt.Errorf("generate slug: %w", err)
			}
		}

		row := s.db.QueryRow(
			ctx,
			`INSERT INTO "Link" (id, "userId", url, slug, password, "expiresAt", "createdAt", "updatedAt")
			 VALUES ($1, $2, $3, $4, $5, $6, now() AT TIME ZONE 'UTC', now() AT TIME ZONE 'UTC')
			 RETURNING `+linkColumns,
			id,
			params.UserID,
			params.URL,
			slug,
			params.PasswordHash,
			expiresAt,
		)

		link, err := scanLink(row)
		if err == nil {
			return link, nil
		}
		if isUniqueViolation(err, "Link_slug_key") {
			if customSlug != "" {
				return Link{}, ErrSlugTaken
			}
			continue
		}
		if isForeignKeyViolation(err, "Link_userId_fkey") {
			return Link{}, ErrUserNotFound
		}
		return Link{}, fmt.Errorf("insert link: %w", err)
	}

	return Link{}, fmt.Errorf("generate unique slug after %d attempts", generatedSlugAttempts)
}

func (s *Store) List(ctx context.Context, userID string, limit, offset int) ([]Link, int64, error) {
	var total int64
	if err := s.db.QueryRow(
		ctx,
		`SELECT count(*) FROM "Link" WHERE "userId" = $1`,
		userID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count links: %w", err)
	}

	rows, err := s.db.Query(
		ctx,
		`SELECT `+linkColumns+`
		 FROM "Link"
		 WHERE "userId" = $1
		 ORDER BY "createdAt" DESC, id DESC
		 LIMIT $2 OFFSET $3`,
		userID,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("query links: %w", err)
	}
	defer rows.Close()

	items := make([]Link, 0, limit)
	for rows.Next() {
		link, err := scanLink(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan link: %w", err)
		}
		items = append(items, link)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate links: %w", err)
	}

	return items, total, nil
}

func (s *Store) Get(ctx context.Context, userID, id string) (Link, error) {
	link, err := scanLink(s.db.QueryRow(
		ctx,
		`SELECT `+linkColumns+` FROM "Link" WHERE id = $1 AND "userId" = $2`,
		id,
		userID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	if err != nil {
		return Link{}, fmt.Errorf("query link: %w", err)
	}
	return link, nil
}

func (s *Store) Update(ctx context.Context, userID, id string, params UpdateParams) (Link, error) {
	setClauses := []string{`"updatedAt" = now() AT TIME ZONE 'UTC'`}
	args := make([]any, 0, 6)
	addArg := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}

	if params.URL.Set {
		if params.URL.Value == nil {
			return Link{}, errors.New("url cannot be null")
		}
		setClauses = append(setClauses, "url = "+addArg(*params.URL.Value))
	}
	if params.Slug.Set {
		if params.Slug.Value == nil {
			return Link{}, errors.New("slug cannot be null")
		}
		setClauses = append(setClauses, "slug = "+addArg(*params.Slug.Value))
	}
	if params.PasswordHash.Set {
		if params.PasswordHash.Value == nil {
			setClauses = append(setClauses, "password = NULL")
		} else {
			setClauses = append(setClauses, "password = "+addArg(*params.PasswordHash.Value))
		}
	}
	if params.ExpiresAt.Set {
		if params.ExpiresAt.Value == nil {
			setClauses = append(setClauses, `"expiresAt" = NULL`)
		} else {
			expiresAt := params.ExpiresAt.Value.UTC()
			setClauses = append(setClauses, `"expiresAt" = `+addArg(expiresAt))
		}
	}

	idArg := addArg(id)
	userIDArg := addArg(userID)
	query := `UPDATE "Link" SET ` + strings.Join(setClauses, ", ") +
		` WHERE id = ` + idArg + ` AND "userId" = ` + userIDArg +
		` RETURNING ` + linkColumns

	link, err := scanLink(s.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	if isUniqueViolation(err, "Link_slug_key") {
		return Link{}, ErrSlugTaken
	}
	if err != nil {
		return Link{}, fmt.Errorf("update link: %w", err)
	}
	return link, nil
}

func (s *Store) Delete(ctx context.Context, userID, id string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete link: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var exists int
	err = tx.QueryRow(
		ctx,
		`SELECT 1 FROM "Link" WHERE id = $1 AND "userId" = $2 FOR UPDATE`,
		id,
		userID,
	).Scan(&exists)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock link: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM "Log" WHERE "linkId" = $1`, id); err != nil {
		return fmt.Errorf("delete link logs: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM "Link" WHERE id = $1 AND "userId" = $2`, id, userID); err != nil {
		return fmt.Errorf("delete link: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete link: %w", err)
	}
	return nil
}

func (s *Store) ListLogs(ctx context.Context, userID, linkID string, limit, offset int) ([]Log, int64, error) {
	var exists bool
	if err := s.db.QueryRow(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM "Link" WHERE id = $1 AND "userId" = $2)`,
		linkID,
		userID,
	).Scan(&exists); err != nil {
		return nil, 0, fmt.Errorf("check link ownership: %w", err)
	}
	if !exists {
		return nil, 0, ErrNotFound
	}

	var total int64
	if err := s.db.QueryRow(
		ctx,
		`SELECT count(*) FROM "Log" WHERE "linkId" = $1`,
		linkID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count link logs: %w", err)
	}

	rows, err := s.db.Query(
		ctx,
		`SELECT `+logColumns+`
		 FROM "Log"
		 WHERE "linkId" = $1
		 ORDER BY "createdAt" DESC, id DESC
		 LIMIT $2 OFFSET $3`,
		linkID,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("query link logs: %w", err)
	}
	defer rows.Close()

	items := make([]Log, 0, limit)
	for rows.Next() {
		log, err := scanLog(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan link log: %w", err)
		}
		items = append(items, log)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate link logs: %w", err)
	}

	return items, total, nil
}
