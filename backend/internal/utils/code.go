package utils

import (
	"crypto/rand"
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
