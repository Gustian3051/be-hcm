package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"reflect"

	"humadify/config"
)

func Encrypt(plainText string) (string, error) {
	key := config.Cfg.EncryptionKeyB
	if len(key) == 0 {
		return "", fmt.Errorf("encryption key not initialized")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	cipherText := aesGCM.Seal(nonce, nonce, []byte(plainText), nil)
	return base64.StdEncoding.EncodeToString(cipherText), nil
}

func Decrypt(encryptedText string) (string, error) {
	key := config.Cfg.EncryptionKeyB
	if len(key) == 0 {
		return "", fmt.Errorf("encryption key not initialized")
	}

	data, err := base64.StdEncoding.DecodeString(encryptedText)
	if err != nil {
		return "", fmt.Errorf("failed to base64 decode ciphertext: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("invalid ciphertext length")
	}

	nonce, cipherText := data[:nonceSize], data[nonceSize:]
	plainText, err := aesGCM.Open(nil, nonce, cipherText, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt ciphertext: %w", err)
	}

	return string(plainText), nil
}

func EncryptStructStrings(input interface{}) (interface{}, error) {
	v := reflect.ValueOf(input)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct but got %s", v.Kind())
	}

	copyValue := reflect.New(v.Type()).Elem()

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := v.Type().Field(i)

		if !field.CanInterface() {
			continue
		}

		switch field.Kind() {
		case reflect.String:
			strVal := field.String()
			if strVal == "" {
				copyValue.Field(i).SetString("")
				continue
			}

			enc, err := Encrypt(strVal)
			if err != nil {
				return nil, fmt.Errorf("failed to encrypt field %s: %w", fieldType.Name, err)
			}
			copyValue.Field(i).SetString(enc)

		case reflect.Struct:
			encVal, err := EncryptStructStrings(field.Interface())
			if err != nil {
				return nil, err
			}
			copyValue.Field(i).Set(reflect.ValueOf(encVal))

		default:
			copyValue.Field(i).Set(field)
		}
	}

	return copyValue.Interface(), nil
}

func DecryptStructStrings(input interface{}) (interface{}, error) {
	v := reflect.ValueOf(input)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct but got %s", v.Kind())
	}

	copyValue := reflect.New(v.Type()).Elem()

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)

		if !field.CanInterface() {
			continue
		}

		switch field.Kind() {
		case reflect.String:
			strVal := field.String()
			if strVal == "" {
				copyValue.Field(i).SetString("")
				continue
			}

			dec, err := Decrypt(strVal)
			if err != nil {
				copyValue.Field(i).SetString(strVal)
				continue
			}
			copyValue.Field(i).SetString(dec)

		case reflect.Struct:
			decVal, err := DecryptStructStrings(field.Interface())
			if err != nil {
				return nil, err
			}
			copyValue.Field(i).Set(reflect.ValueOf(decVal))

		default:
			copyValue.Field(i).Set(field)
		}
	}

	return copyValue.Interface(), nil
}
