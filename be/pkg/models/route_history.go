package models

import (
	"gorm.io/gorm"
)

type RouteHistory struct {
	gorm.Model

	UserID *uint `json:"user_id" gorm:"index"`
	User   *User `json:"user" gorm:"foreignKey:UserID"`

	StartLat       float64                `json:"start_lat"`
	StartLng       float64                `json:"start_lng"`
	StartHint      string                 `json:"start_hint"`
	EndLat         float64                `json:"end_lat"`
	EndLng         float64                `json:"end_lng"`
	EndHint        string                 `json:"end_hint"`
	TotalDistanceM float64                `json:"total_distance_m"`
	TotalDurationS float64                `json:"total_duration_s"`
	RouteGeoJSON   map[string]interface{} `json:"route_geojson" gorm:"serializer:json"`
}
