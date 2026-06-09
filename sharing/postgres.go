package sharing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore is a Postgres-backed implementation of Store.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore opens a connection pool and verifies connectivity.
func NewPostgresStore(ctx context.Context, dsn string) (*PostgresStore, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return &PostgresStore{pool: pool}, nil
}

func (s *PostgresStore) Close() { s.pool.Close() }

func (s *PostgresStore) SaveEntity(ctx context.Context, e Entity) error {
	table := tableFor(e.ResourceType())
	if table == "" {
		return fmt.Errorf("unknown resource type %q", e.ResourceType())
	}
	// table comes from a fixed whitelist (tableFor), so it is not user input.
	q := fmt.Sprintf(
		`INSERT INTO %s (id, name) VALUES ($1, $2)
		 ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`, table)
	_, err := s.pool.Exec(ctx, q, e.EntityID(), e.EntityName())
	return err
}

func (s *PostgresStore) SaveShare(ctx context.Context, sh SharedResource) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO shared_resources
		   (id, resource_type, resource_id, expires_at_utc, type)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (id) DO NOTHING`,
		sh.ID.Hex(), string(sh.ResourceType), sh.ResourceID,
		sh.ExpiresAtUtc, string(sh.Type))
	return err
}

func (s *PostgresStore) Resolve(ctx context.Context, token string, now time.Time) (Resolved, error) {
	id, err := ParseToken(token)
	if err != nil {
		return Resolved{}, err
	}

	var (
		rtype, stype string
		rid          int64
		expires      time.Time
	)
	err = s.pool.QueryRow(ctx,
		`SELECT resource_type, resource_id, expires_at_utc, type
		   FROM shared_resources WHERE id = $1`, id.Hex()).
		Scan(&rtype, &rid, &expires, &stype)
	if errors.Is(err, pgx.ErrNoRows) {
		return Resolved{}, ErrShareNotFound
	}
	if err != nil {
		return Resolved{}, err
	}

	share := SharedResource{
		ID:           id,
		ResourceType: ResourceType(rtype),
		ResourceID:   rid,
		ExpiresAtUtc: expires,
		Type:         ShareType(stype),
	}
	if share.Expired(now) {
		return Resolved{}, ErrShareExpired
	}

	entity, err := s.loadEntity(ctx, share.ResourceType, share.ResourceID)
	if err != nil {
		return Resolved{}, err
	}
	return Resolved{Share: share, Entity: entity}, nil
}

func (s *PostgresStore) SharesFor(ctx context.Context, rt ResourceType, id int64) ([]SharedResource, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, resource_type, resource_id, expires_at_utc, type
		   FROM shared_resources WHERE resource_type = $1 AND resource_id = $2
		   ORDER BY expires_at_utc`, string(rt), id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SharedResource
	for rows.Next() {
		var (
			idHex, rtype, stype string
			rid                 int64
			expires             time.Time
		)
		if err := rows.Scan(&idHex, &rtype, &rid, &expires, &stype); err != nil {
			return nil, err
		}
		guid, err := ParseGuid(idHex)
		if err != nil {
			return nil, fmt.Errorf("bad guid in db: %w", err)
		}
		out = append(out, SharedResource{
			ID:           guid,
			ResourceType: ResourceType(rtype),
			ResourceID:   rid,
			ExpiresAtUtc: expires,
			Type:         ShareType(stype),
		})
	}
	return out, rows.Err()
}

func (s *PostgresStore) ListEntities(ctx context.Context) ([]Entity, error) {
	var out []Entity
	for _, rt := range []ResourceType{ResourceAccount, ResourcePortfolio, ResourceStrategy} {
		table := tableFor(rt)
		rows, err := s.pool.Query(ctx, fmt.Sprintf(`SELECT id, name FROM %s ORDER BY id`, table))
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var (
				id   int64
				name string
			)
			if err := rows.Scan(&id, &name); err != nil {
				rows.Close()
				return nil, err
			}
			e, err := newEntity(rt, id, name)
			if err != nil {
				rows.Close()
				return nil, err
			}
			out = append(out, e)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *PostgresStore) loadEntity(ctx context.Context, rt ResourceType, id int64) (Entity, error) {
	table := tableFor(rt)
	if table == "" {
		return nil, ErrEntityNotFound
	}
	var name string
	err := s.pool.QueryRow(ctx, fmt.Sprintf(`SELECT name FROM %s WHERE id = $1`, table), id).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrEntityNotFound
	}
	if err != nil {
		return nil, err
	}
	return newEntity(rt, id, name)
}
