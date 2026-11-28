package models

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"sync"

	"github.com/gobuffalo/envy"
	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

// The password hash is a setting of the benchmark (ADR 0042, section 9.3).
//
//	PASSWORD_HASH=argon2id  Table 1: argon2id with m=65536 KiB, t=3, p=4 (the spinup parameters).
//	PASSWORD_HASH=bcrypt    Table 2: bcrypt with bcrypt.DefaultCost (10), the default of buffalo-auth.
//
// A check reads the algorithm from the prefix of the stored hash, so both formats verify.
const (
	argonMemory  = 64 * 1024
	argonTime    = 3
	argonThreads = 4
	argonKeyLen  = 32
	argonSaltLen = 16
)

// HashPassword returns the hash of the password in the format that PASSWORD_HASH selects.
func HashPassword(password string) (string, error) {
	if envy.Get("PASSWORD_HASH", "argon2id") == "bcrypt" {
		h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		return string(h), err
	}
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	enc := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads,
		enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// CheckPassword reports whether the password matches the stored hash.
func CheckPassword(hash, password string) bool {
	if strings.HasPrefix(hash, "$argon2id$") {
		var (
			version, m, t uint32
			p             uint8
		)
		parts := strings.Split(hash, "$")
		if len(parts) != 6 {
			return false
		}
		if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
			return false
		}
		if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
			return false
		}
		salt, err := base64.RawStdEncoding.DecodeString(parts[4])
		if err != nil {
			return false
		}
		want, err := base64.RawStdEncoding.DecodeString(parts[5])
		if err != nil {
			return false
		}
		got := argon2.IDKey([]byte(password), salt, t, m, p, uint32(len(want)))
		return subtle.ConstantTimeCompare(got, want) == 1
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

var (
	dummyOnce sync.Once
	dummyHash string
)

// DummyCheck spends the time of one hash check. A sign-in with an unknown email calls it,
// so the answer time does not show whether the email exists.
func DummyCheck(password string) {
	dummyOnce.Do(func() { dummyHash, _ = HashPassword("dummy-password") })
	CheckPassword(dummyHash, password)
}
