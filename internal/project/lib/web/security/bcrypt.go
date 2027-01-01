package security

import "golang.org/x/crypto/bcrypt"

// BcryptHash returns the bcrypt hash of the password with a default cost of 10.
func BcryptHash(txt string) (string, error) {
	return BcryptHashWithCost(txt, bcrypt.DefaultCost)
}

// BcryptHashWithCost returns the bcrypt hash of the password at the given cost.
func BcryptHashWithCost(txt string, cst int) (string, error) {
	if cst < bcrypt.MinCost {
		cst = bcrypt.DefaultCost
	}
	sh, err := bcrypt.GenerateFromPassword([]byte(txt), cst)
	if err != nil {
		return "", err
	}
	return string(sh), nil
}

// BcryptVerify verifies that a bcrypt hash matches the given text.
func BcryptVerify(sh string, txt string) bool {
	return bcrypt.CompareHashAndPassword([]byte(sh), []byte(txt)) == nil
}
