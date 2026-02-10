package helper

import (
	"encoding/hex"
	"time"
)

func GenQr(arg string) string {
	payload := arg + time.Now().String()
	return hex.EncodeToString([]byte(payload))
}
