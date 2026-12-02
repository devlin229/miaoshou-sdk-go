package miaoshou

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

// Sign 按公共协议计算签名。path 不含域名和 query，body 必须与发送字节一致。
func Sign(secret, path, key string, timestamp int64, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(secret + path + strconv.FormatInt(timestamp, 10) + key))
	mac.Write(body)
	mac.Write([]byte(secret))
	return hex.EncodeToString(mac.Sum(nil))
}
