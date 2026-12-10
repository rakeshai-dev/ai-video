package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/scrypt"
)

type PasswordStrength struct {
	Valid bool            `json:"valid"`
	Score int             `json:"score"`
	Rules map[string]bool `json:"rules"`
}

var (
	reUpper  = regexp.MustCompile(`[A-Z]`)
	reNumber = regexp.MustCompile(`[0-9]`)
	reSymbol = regexp.MustCompile(`[^A-Za-z0-9]`)
)

func ValidatePasswordStrength(password string) PasswordStrength {
	rules := map[string]bool{
		"minLength":    len(password) >= 12,
		"hasUppercase": reUpper.MatchString(password),
		"hasNumber":    reNumber.MatchString(password),
		"hasSymbol":    reSymbol.MatchString(password),
	}
	score := 0
	for _, ok := range rules {
		if ok {
			score++
		}
	}
	return PasswordStrength{
		Valid: score == 4,
		Score: score,
		Rules: rules,
	}
}

// HashPassword matches Node.js crypto.scryptSync(password, salt, 64) with N=16384, r=8, p=1.
func HashPassword(password, existingSalt string) (hashHex string, salt string, err error) {
	salt = existingSalt
	if salt == "" {
		salt, err = RandomHex(16)
		if err != nil {
			return "", "", err
		}
	}
	dk, err := scrypt.Key([]byte(password), []byte(salt), 16384, 8, 1, 64)
	if err != nil {
		return "", "", err
	}
	return hex.EncodeToString(dk), salt, nil
}

func VerifyPassword(password, expectedHashHex, salt string) bool {
	computedHex, _, err := HashPassword(password, salt)
	if err != nil {
		return false
	}
	a, err1 := hex.DecodeString(computedHex)
	b, err2 := hex.DecodeString(expectedHashHex)
	if err1 != nil || err2 != nil || len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare(a, b) == 1
}

func SHA256Hex(input string) string {
	sum := sha256.Sum256([]byte(input))
	return hex.EncodeToString(sum[:])
}

func TimingSafeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func RandomHex(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func GenerateOTPCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "482910"
	}
	return fmt.Sprintf("%06d", n.Int64()+100000)
}

func deriveAESKey(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

// EncryptAESGCM outputs `aes256gcm:<12B_iv_hex>:<16B_tag_hex>:<cipher_hex>` matching Node.js vault format.
func EncryptAESGCM(plaintext, secret string) (string, error) {
	key := deriveAESKey(secret)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	iv := make([]byte, gcm.NonceSize()) // 12 bytes
	if _, err := rand.Read(iv); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nil, iv, []byte(plaintext), nil)
	tagOffset := len(sealed) - gcm.Overhead()
	cipherBytes := sealed[:tagOffset]
	tagBytes := sealed[tagOffset:]
	return fmt.Sprintf(
		"aes256gcm:%s:%s:%s",
		hex.EncodeToString(iv),
		hex.EncodeToString(tagBytes),
		hex.EncodeToString(cipherBytes),
	), nil
}

func DecryptAESGCM(payload, secret string) (string, error) {
	if payload == "" {
		return "", nil
	}
	if !strings.HasPrefix(payload, "aes256gcm:") {
		return payload, nil
	}
	parts := strings.Split(payload, ":")
	if len(parts) != 4 {
		return "", fmt.Errorf("malformed AES-256-GCM ciphertext")
	}
	iv, err := hex.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	tag, err := hex.DecodeString(parts[2])
	if err != nil {
		return "", err
	}
	cipherBytes, err := hex.DecodeString(parts[3])
	if err != nil {
		return "", err
	}
	key := deriveAESKey(secret)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	combined := append(cipherBytes, tag...)
	plain, err := gcm.Open(nil, iv, combined, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// RFC 4648 Base32 & RFC 6238 TOTP
const base32Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"

func GenerateTOTPSecretBase32(byteLen int) (string, error) {
	raw := make([]byte, byteLen)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	bits := 0
	val := 0
	var out strings.Builder
	for _, b := range raw {
		val = (val << 8) | int(b)
		bits += 8
		for bits >= 5 {
			out.WriteByte(base32Alphabet[(val>>(bits-5))&31])
			bits -= 5
		}
	}
	if bits > 0 {
		out.WriteByte(base32Alphabet[(val<<(5-bits))&31])
	}
	return out.String(), nil
}

func decodeBase32(s string) []byte {
	cleaned := strings.ToUpper(s)
	bits := 0
	val := 0
	var out []byte
	for i := 0; i < len(cleaned); i++ {
		idx := strings.IndexByte(base32Alphabet, cleaned[i])
		if idx < 0 {
			continue
		}
		val = (val << 5) | idx
		bits += 5
		if bits >= 8 {
			out = append(out, byte((val>>(bits-8))&0xff))
			bits -= 8
		}
	}
	return out
}

func ComputeTOTPCode(secretBase32 string, step int64) string {
	key := decodeBase32(secretBase32)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(step))
	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	code := ((int(sum[offset]) & 0x7f) << 24) |
		((int(sum[offset+1]) & 0xff) << 16) |
		((int(sum[offset+2]) & 0xff) << 8) |
		(int(sum[offset+3]) & 0xff)
	return fmt.Sprintf("%06d", code%1_000_000)
}

func CurrentTOTPCode(secretBase32 string) string {
	return ComputeTOTPCode(secretBase32, time.Now().Unix()/30)
}

func VerifyTOTPCode(secretBase32, code string) bool {
	trimmed := strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(trimmed) != 6 {
		return false
	}
	nowStep := time.Now().Unix() / 30
	for _, delta := range []int64{-1, 0, 1} {
		if TimingSafeEqual(ComputeTOTPCode(secretBase32, nowStep+delta), trimmed) {
			return true
		}
	}
	return false
}

func HMACSHA256Hex(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return hex.EncodeToString(mac.Sum(nil))
}
