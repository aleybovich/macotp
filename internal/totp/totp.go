package totp

import (
	"time"

	"github.com/pquerna/otp/totp"
)

func GenerateOTP(seed string) (string, error) {
	return totp.GenerateCode(seed, time.Now())
}

func GetRemainingTime() int {
	return 30 - int(time.Now().Unix()%30)
}
