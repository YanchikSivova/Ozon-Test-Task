package generator

import (
	"crypto/rand"
	"math/big"
)

const (
	alphabet   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
	codeLength = 10
)

func Generate() (string, error) {
	result := make([]byte, codeLength)
	alphabetLen := big.NewInt(int64(len(alphabet)))
	for i := range result {
		index, err := rand.Int(rand.Reader, alphabetLen)
		if err != nil {
			return "", err
		}
		idx := index.Int64()
		result[i] = alphabet[int(idx)]
	}
	return string(result), nil
}
