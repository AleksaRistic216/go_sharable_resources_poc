package sharing

import "time"

// CreateShare builds a new SharedResource for the given entity.
func CreateShare(e Entity, duration time.Duration, shareType ShareType, now time.Time) SharedResource {
	return SharedResource{
		ID:           NewGuid(),
		ResourceType: e.ResourceType(),
		ResourceID:   e.EntityID(),
		ExpiresAtUtc: now.Add(duration),
		Type:         shareType,
	}
}

// ParseToken decodes a share token into its guid. The token is just the guid;
// this thin wrapper names the intent (and is the single place to change if the
// token format ever grows again, e.g. a signature segment).
func ParseToken(token string) (Guid, error) {
	return ParseGuid(token)
}
