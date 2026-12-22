package main

// Kriptografi sesuai mekanisme BPJS:
// - Signature request: base64(HMAC-SHA256(consId + "&" + timestamp, secretKey))
// - Response: LZString compress -> AES-256-CBC encrypt
//   key = sha256(consId + secretKey + timestamp), IV = 16 byte pertama key

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

func generateSignature(consID, secretKey, timestamp string) string {
	return hmacSignature(consID+"&"+timestamp, secretKey)
}

// hmacSignature: base64(HMAC-SHA256(message, key)) sesuai spesifikasi BPJS.
func hmacSignature(message, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func validateSignature(consID, secretKey, timestamp, signature string) bool {
	expected := generateSignature(consID, secretKey, timestamp)
	return hmac.Equal([]byte(expected), []byte(signature))
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	pad := blockSize - len(data)%blockSize
	return append(data, bytes.Repeat([]byte{byte(pad)}, pad)...)
}

func gzipCompress(data []byte) []byte {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write(data)
	_ = zw.Close()
	return buf.Bytes()
}

// encryptResponseGzip meniru Rekam Medis: gZip lalu AES-256-CBC dengan
// key = sha256(consId + secretKey + kodeRS).
func encryptResponseGzip(consID, secretKey, kodeRS, plain string) (string, error) {
	compressed := gzipCompress([]byte(plain))

	keyHash := sha256.Sum256([]byte(consID + secretKey + kodeRS))
	block, err := aes.NewCipher(keyHash[:])
	if err != nil {
		return "", err
	}
	iv := keyHash[:aes.BlockSize]

	padded := pkcs7Pad(compressed, block.BlockSize())
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, padded)

	return base64.StdEncoding.EncodeToString(out), nil
}

// encryptResponse meniru response BPJS: kompres LZString lalu AES-256-CBC.
func encryptResponse(consID, secretKey, timestamp, plain string) (string, error) {
	compressed := compressToEncodedURIComponent(plain)

	keyHash := sha256.Sum256([]byte(consID + secretKey + timestamp))
	block, err := aes.NewCipher(keyHash[:])
	if err != nil {
		return "", err
	}
	iv := keyHash[:aes.BlockSize]

	padded := pkcs7Pad([]byte(compressed), block.BlockSize())
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, padded)

	return base64.StdEncoding.EncodeToString(out), nil
}
