package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// hashIter dapat diturunkan pada tes agar cepat.
var hashIter = 120000

func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, password)
	var out []byte
	for block := uint32(1); len(out) < keyLen; block++ {
		prf.Reset()
		prf.Write(salt)
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], block)
		prf.Write(b[:])
		u := prf.Sum(nil)
		t := append([]byte{}, u...)
		for i := 1; i < iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

func hashPassword(pw string) (salt, hash string) {
	s := make([]byte, 16)
	if _, err := rand.Read(s); err != nil {
		panic(err)
	}
	return hex.EncodeToString(s), hex.EncodeToString(pbkdf2SHA256([]byte(pw), s, hashIter, 32))
}

func checkPassword(u *User, pw string) bool {
	s, err := hex.DecodeString(u.Salt)
	if err != nil {
		return false
	}
	want := pbkdf2SHA256([]byte(pw), s, hashIter, 32)
	got, _ := hex.DecodeString(u.Hash)
	return subtle.ConstantTimeCompare(want, got) == 1
}

const sessionCookie = "margina_session"

func sign(secret, msg string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(msg))
	return hex.EncodeToString(m.Sum(nil))
}

func makeSession(secret string, uid int, ttl time.Duration) string {
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%d|%d", uid, time.Now().Add(ttl).Unix())))
	return payload + "." + sign(secret, payload)
}

// parseSession mengembalikan id pengguna dari cookie yang sah dan belum kedaluwarsa.
func parseSession(secret, value string) (int, bool) {
	i := strings.LastIndexByte(value, '.')
	if i < 0 {
		return 0, false
	}
	payload, mac := value[:i], value[i+1:]
	if !hmac.Equal([]byte(mac), []byte(sign(secret, payload))) {
		return 0, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return 0, false
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) != 2 {
		return 0, false
	}
	uid, err1 := strconv.Atoi(parts[0])
	exp, err2 := strconv.ParseInt(parts[1], 10, 64)
	if err1 != nil || err2 != nil || time.Now().Unix() > exp {
		return 0, false
	}
	return uid, true
}

func csrfToken(secret, sessionValue string) string { return sign(secret, "csrf|"+sessionValue) }

func setCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: maxAge})
}
