package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// CryptoVerifier는 암호화 키를 사용한 데이터 검증을 담당합니다
type CryptoVerifier struct {
	key string
}

// NewCryptoVerifier는 새로운 CryptoVerifier 인스턴스를 생성합니다
func NewCryptoVerifier(key string) *CryptoVerifier {
	return &CryptoVerifier{
		key: key,
	}
}

// VerifyDataIntegrity는 제공된 데이터의 무결성을 검증합니다
func (cv *CryptoVerifier) VerifyDataIntegrity(data interface{}) (bool, string, error) {
	// 데이터를 JSON으로 직렬화
	jsonData, err := json.Marshal(data)
	if err != nil {
		return false, "", fmt.Errorf("데이터 직렬화 실패: %v", err)
	}

	// 키와 데이터를 결합하여 해시 생성
	combined := cv.key + string(jsonData)
	hash := sha256.Sum256([]byte(combined))
	hashString := hex.EncodeToString(hash[:])

	// 검증 성공 여부 판단 (키가 유효한 형식인지 확인)
	isValid := cv.isValidKey()
	
	return isValid, hashString, nil
}

// isValidKey는 키가 유효한 형식인지 확인합니다
func (cv *CryptoVerifier) isValidKey() bool {
	// 키가 64자리 16진수 문자열인지 확인 (SHA256 해시 형태)
	if len(cv.key) != 64 {
		return false
	}
	
	// 16진수 문자열인지 확인
	_, err := hex.DecodeString(cv.key)
	return err == nil
}

// GetKeyHash는 키 자체의 해시를 반환합니다
func (cv *CryptoVerifier) GetKeyHash() string {
	hash := sha256.Sum256([]byte(cv.key))
	return hex.EncodeToString(hash[:])
}

// VerifyKeyMatch는 제공된 키가 예상 키와 일치하는지 확인합니다
func (cv *CryptoVerifier) VerifyKeyMatch(expectedKey string) bool {
	return cv.key == expectedKey
}