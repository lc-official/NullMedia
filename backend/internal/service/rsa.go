package service

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type RSAService struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

func NewRSAService(privateKeyPath, publicKeyPath string) (*RSAService, error) {
	service := &RSAService{}

	dir := filepath.Dir(privateKeyPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create keys directory: %w", err)
	}

	if _, err := os.Stat(privateKeyPath); os.IsNotExist(err) {
		if err := service.generateAndSaveKeys(privateKeyPath, publicKeyPath); err != nil {
			return nil, err
		}
	}

	privateKeyData, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}

	block, _ := pem.Decode(privateKeyData)
	if block == nil {
		return nil, errors.New("failed to decode private key PEM")
	}

	service.privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	service.publicKey = &service.privateKey.PublicKey

	return service, nil
}

func (s *RSAService) generateAndSaveKeys(privateKeyPath, publicKeyPath string) error {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate private key: %w", err)
	}

	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}
	if err := os.WriteFile(privateKeyPath, pem.EncodeToMemory(privateKeyPEM), 0600); err != nil {
		return fmt.Errorf("failed to save private key: %w", err)
	}

	publicKeyPEM := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: x509.MarshalPKCS1PublicKey(&privateKey.PublicKey),
	}
	if err := os.WriteFile(publicKeyPath, pem.EncodeToMemory(publicKeyPEM), 0644); err != nil {
		return fmt.Errorf("failed to save public key: %w", err)
	}

	return nil
}

func (s *RSAService) GetPublicKeyPEM() (string, error) {
	publicKeyBytes := x509.MarshalPKCS1PublicKey(s.publicKey)
	publicKeyPEM := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	}
	return string(pem.EncodeToMemory(publicKeyPEM)), nil
}

func (s *RSAService) Encrypt(data []byte) (string, error) {
	encryptedData, err := rsa.EncryptPKCS1v15(rand.Reader, s.publicKey, data)
	if err != nil {
		return "", fmt.Errorf("failed to encrypt: %w", err)
	}

	return base64.StdEncoding.EncodeToString(encryptedData), nil
}

func (s *RSAService) Decrypt(encryptedBase64 string) ([]byte, error) {
	encryptedData, err := base64.StdEncoding.DecodeString(encryptedBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %w", err)
	}

	decryptedData, err := rsa.DecryptPKCS1v15(rand.Reader, s.privateKey, encryptedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	return decryptedData, nil
}
