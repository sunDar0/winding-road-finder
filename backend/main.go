package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/sunDar0/winding-road-finder/backend/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	appQuery "github.com/sunDar0/winding-road-finder/backend/application/query"
	queryRepo "github.com/sunDar0/winding-road-finder/backend/infrastructure/persistence/query"
	queryCtrl "github.com/sunDar0/winding-road-finder/backend/interfaces/controllers/query"
	routes "github.com/sunDar0/winding-road-finder/backend/interfaces/routes"
	"github.com/sunDar0/winding-road-finder/backend/utils"
)

// @title Winding Road Finder API
// @version 1.0
// @description 와인딩 로드 파인더 API 문서
// @host localhost:8080
// @BasePath /api
func main() {
	// .env 파일 로드
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// 환경변수 로드
	config := utils.LoadConfig()

	// 이미지 생성기 초기화
	mapGenerator := utils.NewMapImageGenerator(config)

	r := gin.Default()

	// CORS 설정
	config_cors := cors.DefaultConfig()
	config_cors.AllowOrigins = []string{"http://localhost:3000"}
	config_cors.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config_cors.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	r.Use(cors.New(config_cors))

	// 정적 파일 서빙 설정
	r.Static("/images", "./public/images")

	// Swagger 설정
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// CQRS 의존성 주입 및 라우트 등록
	courseRepo := queryRepo.NewCourseQueryRepository()
	courseService := appQuery.NewCourseQueryService(courseRepo)
	recRepo := queryRepo.NewRecommendationQueryRepository()
	recService := appQuery.NewRecommendationQueryService(recRepo, courseRepo)
	controller := queryCtrl.NewCourseQueryController(courseService, recService, mapGenerator)
	routes.RegisterRoutes(r, controller)

	r.Run(":8080")
}
