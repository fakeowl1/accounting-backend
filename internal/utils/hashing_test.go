package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func TestGenerateToken(t *testing.T) {
	wantLength := 32
	got, err := GenerateToken(32)

	assert.NoError(t, err)
	assert.Len(t, got, wantLength)
}

func TestHashPassword_Success(t *testing.T) {
	password := "mySecretPassword123"

	hashed, err := HashPassword(password)

	assert.NoError(t, err)
	assert.NotEmpty(t, hashed)

	err = bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password))
	assert.NoError(t, err)
}

func TestCheckPassword_Scenarios(t *testing.T) {
	correctPassword := "secure_password_here"
	wrongPassword := "incorrect_password"

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(correctPassword), bcrypt.MinCost)
	assert.NoError(t, err)
	validHash := string(hashedBytes)

	assert.True(t, CheckPassword(validHash, correctPassword), "Should return true for correct password match")

	assert.False(t, CheckPassword(validHash, wrongPassword), "Should return false and cover internal error branches")

	assert.False(t, CheckPassword("completely-invalid-hash-string", correctPassword), "Should handle crypto decoding failures gracefully")
}
