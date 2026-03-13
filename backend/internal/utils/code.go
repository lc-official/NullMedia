package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

func GenerateRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes)[:length], nil
}

func GenerateCode() (string, error) {
	part1, err := GenerateRandomString(4)
	if err != nil {
		return "", err
	}
	part2, err := GenerateRandomString(4)
	if err != nil {
		return "", err
	}
	part3, err := GenerateRandomString(4)
	if err != nil {
		return "", err
	}
	part4, err := GenerateRandomString(4)
	if err != nil {
		return "", err
	}
	return part1 + "-" + part2 + "-" + part3 + "-" + part4, nil
}

func Hash(str string) string {
	hash := sha256.New()
	hash.Write([]byte(str))
	return hex.EncodeToString(hash.Sum(nil))
}
