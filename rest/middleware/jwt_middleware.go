package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"log"
	"net/http"
	"strings"
)

func JwtMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// authentication check
		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "Authorization Header is Missing!", http.StatusUnauthorized)
			return
		}
		parts := strings.Split(token, " ")
		if len(parts) < 2 || len(parts) > 2 {
			http.Error(w, "Authorization Header is not valid!", http.StatusUnauthorized)
			return
		}
		jwt := strings.Split(parts[1], ".")
		header := jwt[0]
		payload := jwt[1]
		signature := jwt[2]
		message := header + "." + payload
		msgByteArr := []byte(message)
		hmac := hmac.New(sha256.New, []byte("secret"))
		hmac.Write(msgByteArr)
		s := hmac.Sum(nil)
		newSignature := base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(s)

		if newSignature != signature {
			http.Error(w, "Permision Denied", http.StatusUnauthorized)
			return
		}
		log.Println("logged")
		next.ServeHTTP(w, r)
	})
}
