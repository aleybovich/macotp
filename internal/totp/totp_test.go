package totp

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetRemainingTime(t *testing.T) {
	remaining := GetRemainingTime()
	assert.GreaterOrEqual(t, remaining, 0)
	assert.LessOrEqual(t, remaining, 30)
}

func TestGenerateOTP(t *testing.T) {
	seed := "JBSWY3DPEHPK3PXP" // Example seed
	otp, err := GenerateOTP(seed)
	assert.NoError(t, err)
	assert.Len(t, otp, 6)
}
