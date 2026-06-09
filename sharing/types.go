package sharing

import "time"

// ShareType controls who is allowed to open a share.
type ShareType string

const (
	SharePublic         ShareType = "public"
	ShareOnlyRegistered ShareType = "only_registered"
	ShareInviteOnly     ShareType = "invite_only"
)

// ResourceType is one of the shareable entity kinds.
type ResourceType string

const (
	ResourceAccount   ResourceType = "account"
	ResourcePortfolio ResourceType = "portfolio"
	ResourceStrategy  ResourceType = "strategy"
)

// Entity is any object that can be shared. Each shareable kind
// (TradingAccount, Portfolio, Strategy) implements it.
type Entity interface {
	ResourceType() ResourceType
	EntityID() int64
	EntityName() string
}

type TradingAccount struct {
	ID   int64
	Name string
}

func (a TradingAccount) ResourceType() ResourceType { return ResourceAccount }
func (a TradingAccount) EntityID() int64            { return a.ID }
func (a TradingAccount) EntityName() string         { return a.Name }

type Portfolio struct {
	ID   int64
	Name string
}

func (p Portfolio) ResourceType() ResourceType { return ResourcePortfolio }
func (p Portfolio) EntityID() int64            { return p.ID }
func (p Portfolio) EntityName() string         { return p.Name }

type Strategy struct {
	ID   int64
	Name string
}

func (s Strategy) ResourceType() ResourceType { return ResourceStrategy }
func (s Strategy) EntityID() int64            { return s.ID }
func (s Strategy) EntityName() string         { return s.Name }

// SharedResource is one share record. The same underlying entity can
// have many SharedResources, each with its own id, expiry and rules.
type SharedResource struct {
	ID Guid `json:"id"`

	// The entity this share points at.
	ResourceType ResourceType `json:"resourceType"`
	ResourceID   int64        `json:"resourceId"`

	ExpiresAtUtc time.Time `json:"expiresAtUtc"`
	Type         ShareType `json:"type"`
}

// Token is the value handed out in a share link. It is just the random guid —
// the unguessable secret that identifies the share.
func (s SharedResource) Token() string {
	return s.ID.Hex()
}

// Expired reports whether the share is past its expiry at time now.
func (s SharedResource) Expired(now time.Time) bool {
	return now.After(s.ExpiresAtUtc)
}
