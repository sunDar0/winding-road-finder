package query

import (
	"fmt"
	"time"

	"github.com/sunDar0/winding-road-finder/backend/domain/course"
	"github.com/sunDar0/winding-road-finder/backend/domain/recommendation"
	"github.com/sunDar0/winding-road-finder/backend/utils"
)

// VerificationService는 데이터 검증 서비스입니다
type VerificationService struct {
	verifier *utils.CryptoVerifier
}

// NewVerificationService는 새로운 VerificationService 인스턴스를 생성합니다
func NewVerificationService(key string) *VerificationService {
	return &VerificationService{
		verifier: utils.NewCryptoVerifier(key),
	}
}

// VerificationResult는 검증 결과를 나타냅니다
type VerificationResult struct {
	IsValid     bool      `json:"isValid"`
	DataHash    string    `json:"dataHash"`
	KeyHash     string    `json:"keyHash"`
	Timestamp   time.Time `json:"timestamp"`
	Message     string    `json:"message"`
	DataSummary DataSummary `json:"dataSummary"`
}

// DataSummary는 검증된 데이터의 요약 정보입니다
type DataSummary struct {
	CoursesCount        int `json:"coursesCount"`
	RecommendationsCount int `json:"recommendationsCount"`
	TotalRegions        int `json:"totalRegions"`
}

// VerifySystemData는 시스템의 모든 데이터를 검증합니다
func (vs *VerificationService) VerifySystemData(courseRepo course.CourseQueryRepository, recRepo recommendation.RecommendationRepository) (*VerificationResult, error) {
	// 코스 데이터 조회
	courses, err := courseRepo.FindAll("", "", "")
	if err != nil {
		return nil, fmt.Errorf("코스 데이터 조회 실패: %v", err)
	}

	// 추천 데이터 조회
	recommendations, err := recRepo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("추천 데이터 조회 실패: %v", err)
	}

	// 전체 데이터 구조 생성
	systemData := map[string]interface{}{
		"courses":        courses,
		"recommendations": recommendations,
		"timestamp":      time.Now().Unix(),
	}

	// 데이터 무결성 검증
	isValid, dataHash, err := vs.verifier.VerifyDataIntegrity(systemData)
	if err != nil {
		return nil, fmt.Errorf("데이터 검증 실패: %v", err)
	}

	// 지역 수 계산
	regionMap := make(map[string]bool)
	for _, course := range courses {
		regionMap[course.Region] = true
	}

	// 검증 결과 생성
	result := &VerificationResult{
		IsValid:   isValid,
		DataHash:  dataHash,
		KeyHash:   vs.verifier.GetKeyHash(),
		Timestamp: time.Now(),
		DataSummary: DataSummary{
			CoursesCount:         len(courses),
			RecommendationsCount: len(recommendations),
			TotalRegions:         len(regionMap),
		},
	}

	if isValid {
		result.Message = "데이터 검증이 성공적으로 완료되었습니다."
	} else {
		result.Message = "데이터 검증에 실패했습니다. 키가 유효하지 않습니다."
	}

	return result, nil
}

// VerifySpecificData는 특정 데이터를 검증합니다
func (vs *VerificationService) VerifySpecificData(data interface{}) (*VerificationResult, error) {
	isValid, dataHash, err := vs.verifier.VerifyDataIntegrity(data)
	if err != nil {
		return nil, fmt.Errorf("데이터 검증 실패: %v", err)
	}

	result := &VerificationResult{
		IsValid:   isValid,
		DataHash:  dataHash,
		KeyHash:   vs.verifier.GetKeyHash(),
		Timestamp: time.Now(),
	}

	if isValid {
		result.Message = "데이터 검증이 성공적으로 완료되었습니다."
	} else {
		result.Message = "데이터 검증에 실패했습니다."
	}

	return result, nil
}