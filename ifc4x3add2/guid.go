package ifc4x3add2

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

// ifcGUIDAlphabet is the 64-character alphabet IFC uses for its 22-character
// GlobalId.
const ifcGUIDAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz_$"

// NewGlobalID returns a random IFC GlobalId (a version-4 UUID in IFC's
// 22-character base-64 form).
func NewGlobalID() IfcGloballyUniqueId {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(fmt.Sprintf("ifc4: random GlobalId: %v", err))
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	return GlobalIDFromBytes(raw)
}

// GlobalIDFromBytes encodes 16 UUID bytes as an IFC GlobalId.
func GlobalIDFromBytes(raw [16]byte) IfcGloballyUniqueId {
	n := new(big.Int).SetBytes(raw[:])
	out := make([]byte, 22)
	mask := big.NewInt(63)
	for i := 21; i >= 0; i-- {
		d := new(big.Int).And(n, mask)
		out[i] = ifcGUIDAlphabet[d.Int64()]
		n.Rsh(n, 6)
	}
	return IfcGloballyUniqueId(out)
}

// ParseGlobalID decodes an IFC GlobalId into its 16 UUID bytes.
func ParseGlobalID(id IfcGloballyUniqueId) ([16]byte, error) {
	var raw [16]byte
	if len(id) != 22 {
		return raw, fmt.Errorf("ifc4: GlobalId %q is %d characters, want 22", id, len(id))
	}
	n := new(big.Int)
	for i := 0; i < len(id); i++ {
		d := strings.IndexByte(ifcGUIDAlphabet, id[i])
		if d < 0 {
			return raw, fmt.Errorf("ifc4: GlobalId %q has invalid character %q", id, id[i])
		}
		n.Lsh(n, 6)
		n.Or(n, big.NewInt(int64(d)))
	}
	if n.BitLen() > 128 {
		return raw, fmt.Errorf("ifc4: GlobalId %q overflows 128 bits", id)
	}
	b := n.Bytes()
	copy(raw[16-len(b):], b)
	return raw, nil
}

// ParseUUID parses a canonical UUID string (8-4-4-4-12) and returns its IFC
// GlobalId.
func ParseUUID(s string) (IfcGloballyUniqueId, error) {
	clean := strings.ReplaceAll(strings.TrimSpace(s), "-", "")
	if len(clean) != 32 {
		return "", fmt.Errorf("ifc4: UUID %q is not 32 hex digits", s)
	}
	b, err := hex.DecodeString(clean)
	if err != nil {
		return "", fmt.Errorf("ifc4: UUID %q: %w", s, err)
	}
	var raw [16]byte
	copy(raw[:], b)
	return GlobalIDFromBytes(raw), nil
}
