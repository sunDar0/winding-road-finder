package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/sunDar0/winding-road-finder/backend/domain/course"
)

// MapImageGenerator는 Headless Browser로 경로 지도 스크린샷을 생성합니다.
type MapImageGenerator struct {
	config *Config
}

func NewMapImageGenerator(config *Config) *MapImageGenerator {
	return &MapImageGenerator{config: config}
}

type directionsResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Route   struct {
		Traoptimal []struct {
			Path [][]float64 `json:"path"`
		} `json:"traoptimal"`
	} `json:"route"`
}

func (g *MapImageGenerator) GenerateImageForCourse(courseAgg *course.CourseAggregate) error {
	if !g.config.IsNaverConfigValid() {
		return fmt.Errorf("네이버 API 설정이 유효하지 않습니다")
	}
	if len(courseAgg.Nav) < 2 {
		return fmt.Errorf("코스 %d: 내비게이션 데이터가 부족합니다", courseAgg.ID)
	}

	thumbPath := fmt.Sprintf("public/images/courses/thumbnails/course-%d.png", courseAgg.ID)
	detailPath := fmt.Sprintf("public/images/courses/detail/course-%d.png", courseAgg.ID)

	if fileExists(thumbPath) && fileExists(detailPath) {
		return nil
	}

	if err := g.ensureDirectories(); err != nil {
		return err
	}

	routePath := g.fetchRoutePath(courseAgg.Nav)

	if !fileExists(thumbPath) {
		if err := g.generateImage(courseAgg, 500, 500, routePath, thumbPath); err != nil {
			return err
		}
	}
	if !fileExists(detailPath) {
		if err := g.generateImage(courseAgg, 800, 600, routePath, detailPath); err != nil {
			return err
		}
	}

	fmt.Printf("코스 %d (%s) 이미지 생성 완료\n", courseAgg.ID, courseAgg.Name)
	return nil
}

func (g *MapImageGenerator) ForceGenerateImageForCourse(courseAgg *course.CourseAggregate) error {
	if !g.config.IsNaverConfigValid() {
		return fmt.Errorf("네이버 API 설정이 유효하지 않습니다")
	}
	if len(courseAgg.Nav) < 2 {
		return fmt.Errorf("코스 %d: 내비게이션 데이터가 부족합니다", courseAgg.ID)
	}

	if err := g.ensureDirectories(); err != nil {
		return err
	}

	routePath := g.fetchRoutePath(courseAgg.Nav)
	if routePath != nil {
		fmt.Printf("코스 %d: Directions API에서 %d개 경로 좌표 획득\n", courseAgg.ID, len(routePath))
	} else {
		fmt.Printf("코스 %d: Directions API 실패, nav 포인트로 직선 표시\n", courseAgg.ID)
	}

	thumbPath := fmt.Sprintf("public/images/courses/thumbnails/course-%d.png", courseAgg.ID)
	if err := g.generateImage(courseAgg, 500, 500, routePath, thumbPath); err != nil {
		return fmt.Errorf("썸네일 생성 실패 (코스 %d): %v", courseAgg.ID, err)
	}

	detailPath := fmt.Sprintf("public/images/courses/detail/course-%d.png", courseAgg.ID)
	if err := g.generateImage(courseAgg, 800, 600, routePath, detailPath); err != nil {
		return fmt.Errorf("상세 이미지 생성 실패 (코스 %d): %v", courseAgg.ID, err)
	}

	fmt.Printf("코스 %d (%s) 이미지 강제 갱신 완료\n", courseAgg.ID, courseAgg.Name)
	return nil
}

// generateImage는 Leaflet 지도를 headless Chrome으로 렌더링하고 스크린샷을 저장합니다.
func (g *MapImageGenerator) generateImage(courseAgg *course.CourseAggregate, width, height int, routePath [][]float64, filePath string) error {
	// 경로가 없으면 nav 포인트로 대체
	points := routePath
	if len(points) < 2 {
		points = make([][]float64, len(courseAgg.Nav))
		for i, nav := range courseAgg.Nav {
			points[i] = []float64{nav.Geolocation.Longitude, nav.Geolocation.Latitude}
		}
	}

	// 좌표를 Leaflet용 [lat, lng] 형식의 JSON으로 변환
	type latLng struct {
		Lat float64 `json:"lat"`
		Lng float64 `json:"lng"`
	}
	coords := make([]latLng, len(points))
	for i, p := range points {
		coords[i] = latLng{Lat: p[1], Lng: p[0]} // Directions: [lng, lat] → Leaflet: {lat, lng}
	}
	coordsJSON, _ := json.Marshal(coords)

	// 출발/도착 좌표
	startCoord := coords[0]
	endCoord := coords[len(coords)-1]

	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<style>
  * { margin: 0; padding: 0; }
  #map { width: %dpx; height: %dpx; }
</style>
<link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css" />
<script src="https://unpkg.com/leaflet@1.9.4/dist/leaflet.js"></script>
</head>
<body>
<div id="map"></div>
<script>
var coords = %s;
var latlngs = coords.map(function(c) { return [c.lat, c.lng]; });

var map = L.map('map', { zoomControl: false, attributionControl: false });

L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
  maxZoom: 19
}).addTo(map);

// 경로 polyline
var polyline = L.polyline(latlngs, {
  color: '#3B82F6',
  weight: 5,
  opacity: 0.9
}).addTo(map);

// 경로에 맞춰 지도 영역 조정
map.fitBounds(polyline.getBounds(), { padding: [30, 30] });

// 출발 마커 (초록)
L.circleMarker([%f, %f], {
  radius: 8, fillColor: '#22C55E', color: '#fff', weight: 2, fillOpacity: 1
}).addTo(map);

// 도착 마커 (빨강)
L.circleMarker([%f, %f], {
  radius: 8, fillColor: '#EF4444', color: '#fff', weight: 2, fillOpacity: 1
}).addTo(map);

// 타일 로딩 완료 시 signal
map.whenReady(function() {
  setTimeout(function() {
    document.title = 'READY';
  }, 1500);
});
</script>
</body>
</html>`,
		width, height,
		string(coordsJSON),
		startCoord.Lat, startCoord.Lng,
		endCoord.Lat, endCoord.Lng,
	)

	// 임시 HTTP 서버로 HTML 제공 (file:// 프로토콜은 CDN 리소스 차단됨)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("임시 서버 리스너 생성 실패: %v", err)
	}
	serverAddr := listener.Addr().String()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(html))
	})
	srv := &http.Server{Handler: mux}
	go srv.Serve(listener)
	defer srv.Close()

	// Headless Chrome 스크린샷
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var buf []byte
	err = chromedp.Run(ctx,
		chromedp.EmulateViewport(int64(width), int64(height)),
		chromedp.Navigate(fmt.Sprintf("http://%s/", serverAddr)),
		// 타일 로딩 대기 (title이 READY로 바뀔 때까지)
		chromedp.Poll(`document.title === 'READY'`, nil, chromedp.WithPollingInterval(200*time.Millisecond)),
		chromedp.FullScreenshot(&buf, 100),
	)
	if err != nil {
		return fmt.Errorf("스크린샷 생성 실패: %v", err)
	}

	// PNG 저장
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("디렉토리 생성 실패: %v", err)
	}
	return os.WriteFile(filePath, buf, 0644)
}

// fetchRoutePath는 Directions 5 API로 실제 도로 경로 좌표를 가져옵니다.
func (g *MapImageGenerator) fetchRoutePath(navPoints []course.CourseNav) [][]float64 {
	if len(navPoints) < 2 {
		return nil
	}

	start := navPoints[0]
	goal := navPoints[len(navPoints)-1]

	// 순환 코스 감지 (출발/도착 좌표가 거의 동일)
	isCircular := math.Abs(start.Geolocation.Latitude-goal.Geolocation.Latitude) < 0.001 &&
		math.Abs(start.Geolocation.Longitude-goal.Geolocation.Longitude) < 0.001

	if isCircular && len(navPoints) >= 3 {
		// 순환 코스: 중간 지점을 기준으로 2구간으로 나눠서 호출
		mid := len(navPoints) / 2
		firstHalf := navPoints[:mid+1]  // start → middle
		secondHalf := navPoints[mid:]   // middle → end(=start)

		path1 := g.fetchDirections(firstHalf)
		path2 := g.fetchDirections(secondHalf)

		if path1 == nil && path2 == nil {
			return nil
		}
		var combined [][]float64
		if path1 != nil {
			combined = append(combined, path1...)
		}
		if path2 != nil {
			combined = append(combined, path2...)
		}
		return combined
	}

	return g.fetchDirections(navPoints)
}

// fetchDirections는 nav 포인트 배열로 Directions 5 API를 호출합니다.
func (g *MapImageGenerator) fetchDirections(navPoints []course.CourseNav) [][]float64 {
	if len(navPoints) < 2 {
		return nil
	}

	start := navPoints[0]
	goal := navPoints[len(navPoints)-1]
	startParam := fmt.Sprintf("%f,%f", start.Geolocation.Longitude, start.Geolocation.Latitude)
	goalParam := fmt.Sprintf("%f,%f", goal.Geolocation.Longitude, goal.Geolocation.Latitude)

	middlePoints := navPoints[1 : len(navPoints)-1]
	var waypointParam string
	if len(middlePoints) > 0 {
		sampled := sampleWaypoints(middlePoints, 5)
		var parts []string
		for _, p := range sampled {
			parts = append(parts, fmt.Sprintf("%f,%f", p.Geolocation.Longitude, p.Geolocation.Latitude))
		}
		waypointParam = strings.Join(parts, "|")
	}

	apiURL := fmt.Sprintf("https://maps.apigw.ntruss.com/map-direction/v1/driving?start=%s&goal=%s",
		startParam, goalParam)
	if waypointParam != "" {
		apiURL += "&waypoints=" + waypointParam
	}

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		fmt.Printf("Directions API 요청 생성 실패: %v\n", err)
		return nil
	}
	req.Header.Set("x-ncp-apigw-api-key-id", g.config.NaverClientID)
	req.Header.Set("x-ncp-apigw-api-key", g.config.NaverClientSecret)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("Directions API 호출 실패: %v\n", err)
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Directions API 에러: %d %s - %s\n", resp.StatusCode, resp.Status, string(body))
		return nil
	}

	var dirResp directionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&dirResp); err != nil {
		fmt.Printf("Directions API 응답 파싱 실패: %v\n", err)
		return nil
	}

	if dirResp.Code != 0 || len(dirResp.Route.Traoptimal) == 0 || len(dirResp.Route.Traoptimal[0].Path) == 0 {
		fmt.Printf("Directions API: 경로 없음 (code=%d, msg=%s)\n", dirResp.Code, dirResp.Message)
		return nil
	}

	return dirResp.Route.Traoptimal[0].Path
}

func sampleWaypoints(points []course.CourseNav, maxCount int) []course.CourseNav {
	if len(points) <= maxCount {
		return points
	}
	sampled := make([]course.CourseNav, maxCount)
	for i := range maxCount {
		idx := i * (len(points) - 1) / (maxCount - 1)
		sampled[i] = points[idx]
	}
	return sampled
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (g *MapImageGenerator) ensureDirectories() error {
	for _, dir := range []string{"public/images/courses/thumbnails", "public/images/courses/detail"} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("디렉토리 생성 실패 (%s): %v", dir, err)
		}
	}
	return nil
}

