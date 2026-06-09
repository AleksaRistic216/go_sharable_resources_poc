package sharing

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrShareNotFound  = errors.New("share not found")
	ErrShareExpired   = errors.New("share expired")
	ErrEntityNotFound = errors.New("shared entity no longer exists")
)

// Resolved is the result of opening a share token.
type Resolved struct {
	Share  SharedResource
	Entity Entity
}

// Store persists shareable entities and their shares. Implemented by both the
// in-memory MemStore and the Postgres-backed PostgresStore.
type Store interface {
	// SaveEntity registers (or updates) a shareable entity.
	SaveEntity(ctx context.Context, e Entity) error
	// SaveShare persists a share record.
	SaveShare(ctx context.Context, s SharedResource) error
	// Resolve validates a token at time now and returns the share + its entity.
	Resolve(ctx context.Context, token string, now time.Time) (Resolved, error)
	// SharesFor returns every share pointing at the given entity.
	SharesFor(ctx context.Context, rt ResourceType, id int64) ([]SharedResource, error)
	// ListEntities returns every shareable entity.
	ListEntities(ctx context.Context) ([]Entity, error)
}

// entityKey is the in-memory index key for an entity: "<type>:<id>".
func entityKey(rt ResourceType, id int64) string {
	return fmt.Sprintf("%s:%d", rt, id)
}

// tableFor maps a resource type to its entity table. Returns "" for unknown
// types. Used by the Postgres store; kept here next to the entity definitions.
func tableFor(rt ResourceType) string {
	switch rt {
	case ResourceAccount:
		return "trading_accounts"
	case ResourcePortfolio:
		return "portfolios"
	case ResourceStrategy:
		return "strategies"
	default:
		return ""
	}
}

// newEntity reconstructs a concrete Entity from a row's type/id/name.
func newEntity(rt ResourceType, id int64, name string) (Entity, error) {
	switch rt {
	case ResourceAccount:
		return TradingAccount{ID: id, Name: name}, nil
	case ResourcePortfolio:
		return Portfolio{ID: id, Name: name}, nil
	case ResourceStrategy:
		return Strategy{ID: id, Name: name}, nil
	default:
		return nil, ErrEntityNotFound
	}
}
