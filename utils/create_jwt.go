package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
)

type Header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}
type Claim struct {
	Sub         string `json:"sub"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	IsShopOwner string `json:"is_shop_owner"`
}

func CreateJwt(secret string, data Claim) string {
	// convert header and claim to byte arr
	header := Header{
		Alg: "HS256",
		Typ: "JWT",
	}
	byteArrHeader, err := json.Marshal(header)
	if err != nil {
		panic(err)
	}
	byteArrClaim, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	// convert byte arr to base64 url
	headerEnc := base64UrlEncode(byteArrHeader)
	claimEnc := base64UrlEncode(byteArrClaim)
	// concat
	message := headerEnc + "." + claimEnc

	secrByteArr := []byte(secret)
	msgByteArr := []byte(message)

	hmac := hmac.New(sha256.New, secrByteArr)
	hmac.Write(msgByteArr)
	signature := hmac.Sum(nil)

	sigEnc := base64UrlEncode(signature)
	message = message + "." + sigEnc

	return message
}
func base64UrlEncode(data []byte) string {
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(data)
}
