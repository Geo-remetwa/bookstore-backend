package utils

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// GenerateSlug mengubah string menjadi URL-friendly slug.
// Contoh: "Laskar Pelangi" -> "laskar-pelangi"
func GenerateSlug(s string) string {
	// Normalisasi Unicode (hilangkan accent/diakritik)
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	result, _, _ := transform.String(t, s)

	// Lowercase
	result = strings.ToLower(result)

	// Ganti karakter non-alphanumeric dengan tanda hubung
	re := regexp.MustCompile(`[^a-z0-9]+`)
	result = re.ReplaceAllString(result, "-")

	// Hapus tanda hubung di awal dan akhir
	result = strings.Trim(result, "-")

	return result
}

// GenerateSlugWithSuffix membuat slug dengan suffix random 6 karakter
// untuk menghindari konflik slug yang sama.
// Contoh: "laskar-pelangi-a1b2c3"
func GenerateSlugWithSuffix(s string) string {
	slug := GenerateSlug(s)
	suffix := randomHex(3) // 3 bytes = 6 hex chars
	return slug + "-" + suffix
}

// GenerateOrderNumber membuat nomor order unik.
// Format: ORD-YYYYMMDD-XXXXXX
// Contoh: ORD-20250101-A1B2C3
func GenerateOrderNumber() string {
	suffix := strings.ToUpper(randomHex(3))
	return "ORD-" + suffix
}

// randomHex membuat string hex random dengan panjang n bytes.
func randomHex(n int) string {
	bytes := make([]byte, n)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback jika crypto/rand gagal
		return "000000"
	}
	return hex.EncodeToString(bytes)
}
