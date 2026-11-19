package auth

import "github.com/alexedwards/argon2id"

// HashPassword delegates secure salts and PHC encoding to the Argon2id library.
// These implementation defaults remain subject to the team's security ADR.
func HashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, &argon2id.Params{
		Memory: 64 * 1024, Iterations: 3, Parallelism: 2, SaltLength: 16, KeyLength: 32,
	})
}

// VerifyPassword rejects malformed hashes and bounds persisted parameters before hashing.
func VerifyPassword(encoded, password string) bool {
	params, _, _, err := argon2id.DecodeHash(encoded)
	if err != nil || params.Memory != 64*1024 || params.Iterations != 3 ||
		params.Parallelism != 2 || params.SaltLength != 16 || params.KeyLength != 32 {
		return false
	}
	match, err := argon2id.ComparePasswordAndHash(password, encoded)
	return err == nil && match
}
