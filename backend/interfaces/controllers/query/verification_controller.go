package query

import (
	"net/http"

	"github.com/gin-gonic/gin"
	appQuery "github.com/sunDar0/winding-road-finder/backend/application/query"
)

// VerificationController는 데이터 검증 관련 HTTP 요청을 처리합니다
type VerificationController struct {
	verificationService *appQuery.VerificationService
	courseService       *appQuery.CourseQueryService
	recService          *appQuery.RecommendationQueryService
}

// NewVerificationController는 새로운 VerificationController 인스턴스를 생성합니다
func NewVerificationController(
	verificationService *appQuery.VerificationService,
	courseService *appQuery.CourseQueryService,
	recService *appQuery.RecommendationQueryService,
) *VerificationController {
	return &VerificationController{
		verificationService: verificationService,
		courseService:       courseService,
		recService:          recService,
	}
}

// VerifySystemData godoc
// @Summary 시스템 데이터 검증
// @Description 암호화 키를 사용하여 시스템의 모든 데이터를 검증합니다
// @Tags verification
// @Accept json
// @Produce json
// @Success 200 {object} appQuery.VerificationResult
// @Failure 500 {object} map[string]string
// @Router /verification/system [get]
func (vc *VerificationController) VerifySystemData(c *gin.Context) {
	// 레포지토리 인터페이스를 통해 데이터 검증 수행
	courseRepo := vc.courseService.GetRepository()
	recRepo := vc.recService.GetRepository()
	
	result, err := vc.verificationService.VerifySystemData(courseRepo, recRepo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "데이터 검증 중 오류가 발생했습니다",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// VerifyCoursesData godoc
// @Summary 코스 데이터 검증
// @Description 암호화 키를 사용하여 코스 데이터만 검증합니다
// @Tags verification
// @Accept json
// @Produce json
// @Success 200 {object} appQuery.VerificationResult
// @Failure 500 {object} map[string]string
// @Router /verification/courses [get]
func (vc *VerificationController) VerifyCoursesData(c *gin.Context) {
	courseRepo := vc.courseService.GetRepository()
	courses, err := courseRepo.FindAll("", "", "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "코스 데이터 조회 실패",
			"details": err.Error(),
		})
		return
	}

	result, err := vc.verificationService.VerifySpecificData(courses)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "코스 데이터 검증 중 오류가 발생했습니다",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// VerifyRecommendationsData godoc
// @Summary 추천 데이터 검증
// @Description 암호화 키를 사용하여 추천 데이터만 검증합니다
// @Tags verification
// @Accept json
// @Produce json
// @Success 200 {object} appQuery.VerificationResult
// @Failure 500 {object} map[string]string
// @Router /verification/recommendations [get]
func (vc *VerificationController) VerifyRecommendationsData(c *gin.Context) {
	recRepo := vc.recService.GetRepository()
	recommendations, err := recRepo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "추천 데이터 조회 실패",
			"details": err.Error(),
		})
		return
	}

	result, err := vc.verificationService.VerifySpecificData(recommendations)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "추천 데이터 검증 중 오류가 발생했습니다",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}