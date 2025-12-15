package base62

import (
	"fmt"
	"strings"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Encode converts a non-negative integer ID to a Base62 string.
func Encode(num int64) string {
	if num == 0 {
		return "0"
	}

	var out []byte
	for num > 0 {
		rem := int(num % 62)
		out = append(out, alphabet[rem])
		num /= 62
	}

	// reverse
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}

// Decode converts a Base62 string back to its integer ID.
func Decode(s string) (int64, error) {
	if s == "" {
		return 0, fmt.Errorf("empty string")
	}

	var num int64
	for i := 0; i < len(s); i++ {
		idx := strings.IndexByte(alphabet, s[i])
		if idx < 0 {
			return 0, fmt.Errorf("invalid character '%c' in base62 string", s[i])
		}
		num = num*62 + int64(idx)
	}
	return num, nil
}
