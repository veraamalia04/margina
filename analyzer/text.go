package analyzer

import (
	"regexp"
	"strings"
	"unicode"
)

var stopwords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`yang dan di ke dari dalam untuk pada dengan ini itu atau adalah akan juga sebagai oleh
	karena sehingga agar saya kami kita mereka dia ia tidak bukan ada dapat bisa lebih sangat
	sudah telah masih hanya serta namun tetapi jika maka para suatu sebuah setiap antara
	tersebut hal saat ketika setelah sebelum bahwa yaitu yakni dll dsb the of a an and to is`) {
		m[w] = true
	}
	return m
}()

var abbr = regexp.MustCompile(`(?i)\b(dr|prof|ir|dll|dsb|yth|no|hlm|tsb|spt|mis|dkk)\.`)

// SplitSentences memisahkan teks menjadi kalimat (minimal 3 kata).
func SplitSentences(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	text = abbr.ReplaceAllString(text, "${1}<DOT>")
	runes := []rune(text)
	var parts []string
	var cur []rune
	flush := func() {
		parts = append(parts, string(cur))
		cur = cur[:0]
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\n' {
			flush()
			continue
		}
		cur = append(cur, r)
		if r == '.' || r == '!' || r == '?' {
			j := i + 1
			if j < len(runes) && unicode.IsSpace(runes[j]) {
				k := j
				for k < len(runes) && unicode.IsSpace(runes[k]) && runes[k] != '\n' {
					k++
				}
				if k < len(runes) {
					n := runes[k]
					if unicode.IsUpper(n) || unicode.IsDigit(n) || n == '"' || n == '\'' || n == '(' {
						flush()
						i = k - 1
					}
				}
			}
		}
	}
	flush()
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(strings.ReplaceAll(p, "<DOT>", "."))
		if len(strings.Fields(p)) >= 3 {
			out = append(out, p)
		}
	}
	return out
}

var token = regexp.MustCompile(`[a-z0-9]+`)

var suffixes = []string{"kan", "nya", "lah", "kah", "an", "i"}
var prefixes = []string{"meng", "meny", "mem", "men", "me", "peng", "peny", "pem", "pen", "per", "ber", "ter", "di", "ke", "se"}

// Stem adalah stemmer sederhana (pelepas imbuhan umum).
func Stem(t string) string {
	if len(t) <= 4 {
		return t
	}
	for _, s := range suffixes {
		if strings.HasSuffix(t, s) && len(t)-len(s) >= 4 {
			t = t[:len(t)-len(s)]
			break
		}
	}
	for _, p := range prefixes {
		if strings.HasPrefix(t, p) && len(t)-len(p) >= 4 {
			t = t[len(p):]
			break
		}
	}
	return t
}

// Normalize: huruf kecil, buang stopword dan token 1 huruf, lalu stemming.
func Normalize(text string) string {
	toks := token.FindAllString(strings.ToLower(text), -1)
	out := make([]string, 0, len(toks))
	for _, t := range toks {
		if stopwords[t] || len(t) <= 1 {
			continue
		}
		out = append(out, Stem(t))
	}
	return strings.Join(out, " ")
}
