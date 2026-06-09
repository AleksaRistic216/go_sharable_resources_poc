package sharing

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Guid is a 128-bit identifier, rendered as 32 lowercase hex chars
// (the equivalent of C#'s Guid "N" format).
type Guid [16]byte

func NewGuid() Guid {
	var g Guid
	if _, err := rand.Read(g[:]); err != nil {
		panic(fmt.Sprintf("sharing: cannot read randomness: %v", err))
	}
	// Set RFC 4122 version (4) and variant bits, like a real UUIDv4.
	g[6] = (g[6] & 0x0f) | 0x40
	g[8] = (g[8] & 0x3f) | 0x80
	return g
}

func (g Guid) Hex() string {
	return hex.EncodeToString(g[:])
}

// MarshalJSON renders the guid as its 32-char hex string instead of a byte array.
func (g Guid) MarshalJSON() ([]byte, error) {
	return json.Marshal(g.Hex())
}

func (g *Guid) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := ParseGuid(s)
	if err != nil {
		return err
	}
	*g = parsed
	return nil
}

func ParseGuid(s string) (Guid, error) {
	var g Guid
	b, err := hex.DecodeString(s)
	if err != nil {
		return g, fmt.Errorf("invalid guid hex: %w", err)
	}
	if len(b) != len(g) {
		return g, fmt.Errorf("invalid guid length: got %d bytes, want %d", len(b), len(g))
	}
	copy(g[:], b)
	return g, nil
}
