// Copyright the open-caption authors
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
)

// A password in config.yaml (admin_password, operator_password, viewer_password) is kept as a digest, never as the
// password itself:
//
//	sha256:<64 hex digits>    the SHA-256 of the password
//	sha512:<128 hex digits>   the SHA-512 of the password
//
// open-caption --hash-password makes one. A password written in plain text (or as a sha1: digest, which earlier versions
// also read) is refused when the file is loaded. A digest cannot be shown again, only checked.

type hashScheme struct {
	name string
	size int // bytes in the digest
	sum  func([]byte) []byte
}

var hashSchemes = []hashScheme{
	{"sha256", sha256.Size, func(b []byte) []byte { s := sha256.Sum256(b); return s[:] }},
	{"sha512", sha512.Size, func(b []byte) []byte { s := sha512.Sum512(b); return s[:] }},
}

// parsedPassword is a stored password taken apart: a scheme and its digest, or what is wrong with it.
type parsedPassword struct {
	scheme *hashScheme
	digest []byte
	bad    string // the problem with a value that is not a usable digest
}

func parsePassword(stored string) parsedPassword {
	if stored == "" {
		return parsedPassword{bad: "must not be empty"}
	}
	for i := range hashSchemes {
		sc := &hashSchemes[i]
		hexDigits, ok := strings.CutPrefix(stored, sc.name+":")
		if !ok {
			continue
		}
		d, err := hex.DecodeString(hexDigits)
		if err != nil || len(d) != sc.size {
			return parsedPassword{bad: fmt.Sprintf("starts with %q but is not a %s digest of %d hex characters (make one with open-caption --hash-password)",
				sc.name+":", sc.name, 2*sc.size)}
		}
		return parsedPassword{scheme: sc, digest: d}
	}
	return parsedPassword{bad: "must be a digest (sha256:… or sha512:…), not the password itself: make one with open-caption --hash-password"}
}

// PasswordProblem says what is wrong with a stored password ("" when it is usable).
func PasswordProblem(stored string) string { return parsePassword(stored).bad }

// CheckPassword reports whether given is the password that stored holds (in constant time).
func CheckPassword(stored, given string) bool {
	p := parsePassword(stored)
	if p.scheme == nil {
		return false
	}
	return subtle.ConstantTimeCompare(p.digest, p.scheme.sum([]byte(given))) == 1
}

// SamePassword reports whether two stored passwords are the same password, as far as can be told: two digests only
// when made the same way.
func SamePassword(a, b string) bool {
	pa, pb := parsePassword(a), parsePassword(b)
	if pa.scheme == nil || pb.scheme == nil {
		return false
	}
	return pa.scheme == pb.scheme && subtle.ConstantTimeCompare(pa.digest, pb.digest) == 1
}

// HashPassword is the stored form (sha256:...) of a password, for config.yaml.
func HashPassword(password string) string {
	sc := hashSchemes[0]
	return sc.name + ":" + hex.EncodeToString(sc.sum([]byte(password)))
}

// PasswordID identifies a stored password without revealing it (for noticing that a password changed).
func PasswordID(stored string) [32]byte {
	return sha256.Sum256([]byte(stored))
}
