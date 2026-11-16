package password

import "golang.org/x/crypto/bcrypt"

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-account-timing-only"), bcrypt.DefaultCost)

type Hasher struct{ Cost int }

func (p Hasher) Hash(value string) (string, error) {
	cost := p.Cost
	if cost == 0 {
		cost = bcrypt.DefaultCost
	}
	b, err := bcrypt.GenerateFromPassword([]byte(value), cost)
	return string(b), err
}
func (Hasher) Verify(hash, value string) bool {
	if hash == "" {
		hash = string(dummyHash)
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(value)) == nil
}
