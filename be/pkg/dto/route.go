package dto

import "time"

type RouteReq struct {
	PointA [2]float64 `json:"pointA"`
	PointB [2]float64 `json:"pointB"`
}

type RouteHistoryResp struct {
	ID             uint                   `json:"id"`
	StartLat       float64                `json:"start_lat"`
	StartLng       float64                `json:"start_lng"`
	EndLat         float64                `json:"end_lat"`
	EndLng         float64                `json:"end_lng"`
	TotalDistanceM float64                `json:"total_distance_m"`
	TotalDurationS float64                `json:"total_duration_s"`
	RouteGeoJSON   map[string]interface{} `json:"route_geojson" gorm:"serializer:json"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}
