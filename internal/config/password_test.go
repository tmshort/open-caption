// Copyright the open-caption authors
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func hexOf(sum []byte) string { return hex.EncodeToString(sum) }

// A password is a sha256: or sha512: digest (upper-case hex too); the right password passes and any other does not.
func TestPasswordDigestsAreChecked(t *testing.T) {
	s256, s512 := sha256.Sum256([]byte("hunter22")), sha512.Sum512([]byte("hunter22"))
	for name, stored := range map[string]string{
		"sha256":           "sha256:" + hexOf(s256[:]),
		"sha256 uppercase": "sha256:" + strings.ToUpper(hexOf(s256[:])),
		"sha512":           "sha512:" + hexOf(s512[:]),
		"HashPassword":     HashPassword("hunter22"),
	} {
		if p := PasswordProblem(stored); p != "" {
			t.Errorf("%s: %s", name, p)
		}
		if !CheckPassword(stored, "hunter22") || CheckPassword(stored, "hunter23") || CheckPassword(stored, "") {
			t.Errorf("%s: the right password must pass and a wrong one not", name)
		}
	}
}

// Plain text, the plain: prefix, sha1: digests (all read by earlier versions), malformed digests and an empty value are
// problems that name the way out, and none of them is accepted as any password.
func TestPlainTextSha1AndMalformedPasswordsAreRefused(t *testing.T) {
	for _, stored := range []string{"", "hunter22", "plain:hunter22", "sha1:" + strings.Repeat("0", 40), "sha256:", "sha256:abcd", "sha256:" + strings.Repeat("z", 64), "sha512:" + strings.Repeat("0", 64)} {
		p := PasswordProblem(stored)
		if p == "" {
			t.Errorf("%q should be a problem", stored)
		}
		if stored != "" && !strings.Contains(p, "--hash-password") {
			t.Errorf("%q: the message should say how to make a digest: %q", stored, p)
		}
		if CheckPassword(stored, stored) || CheckPassword(stored, "") {
			t.Errorf("%q must not be accepted as any password", stored)
		}
	}
	if p := PasswordProblem(""); p != "must not be empty" {
		t.Errorf("empty: %q", p)
	}
}

func TestSamePasswordComparesDigests(t *testing.T) {
	h := HashPassword("hunter22")
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{h, h, true}, {h, HashPassword("other"), false}, {h, "sha512:" + hexOf(make([]byte, 64)), false},
		{"hunter22", "hunter22", false}, {h, "hunter22", false}, // a value that is not a digest is not the same as anything
	} {
		if got := SamePassword(c.a, c.b); got != c.want {
			t.Errorf("SamePassword(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

// The file holds digests; a plain-text or sha1 password stops the program from starting, and the message names the setting.
func TestConfigWithDigestsLoadsAndOldFormsAreRefused(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.yaml")
	os.WriteFile(p, []byte("admin_password: "+HashPassword("adminpw1")+"\noperator_password: "+HashPassword("operatorpw1")+"\n"), 0o600)
	c, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(c.AdminPassword, "adminpw1") || !CheckPassword(c.OperatorPassword, "operatorpw1") {
		t.Error("both passwords should check")
	}
	for _, w := range c.Warnings() {
		if strings.Contains(w, "same") {
			t.Errorf("unexpected warning %q", w)
		}
	}
	// the same digest twice is the same password
	os.WriteFile(p, []byte("admin_password: "+HashPassword("samepass1")+"\noperator_password: "+HashPassword("samepass1")+"\n"), 0o600)
	if c, _ = Load(p); !strings.Contains(strings.Join(c.Warnings(), "\n"), "are the same") {
		t.Errorf("warnings: %v", c.Warnings())
	}
	for name, yaml := range map[string]string{
		"admin_password: must be a digest":        "admin_password: adminpw1\noperator_password: " + HashPassword("operatorpw1") + "\n",
		"operator_password: must be a digest":     "admin_password: " + HashPassword("adminpw1") + "\noperator_password: plain:operatorpw1\n",
		"viewer_password: must be a digest":       "admin_password: " + HashPassword("adminpw1") + "\noperator_password: " + HashPassword("operatorpw1") + "\nviewer_password: sha1:" + strings.Repeat("0", 40) + "\n",
		"admin_password: starts with \"sha256:\"": "admin_password: sha256:nothex\noperator_password: " + HashPassword("operatorpw1") + "\n",
	} {
		os.WriteFile(p, []byte(yaml), 0o600)
		if _, err := Load(p); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("want %q in the error: %v", name, err)
		}
	}
}
