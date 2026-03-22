package api

import (
	"context"
	"log"
	"net/http"

	"dana_map/pkg/adapter"
	"dana_map/pkg/cache"
	"dana_map/pkg/database"
	"dana_map/pkg/dto"
	"dana_map/pkg/models"

	"github.com/gin-gonic/gin"
)

type routeService struct {
	DB          database.Database
	RedisClient cache.Cache
	Adapter     *adapter.RestAdapter
	Ctx         *context.Context
}

func NewRouteService(db database.Database, redisClient cache.Cache, adapter *adapter.RestAdapter, ctx *context.Context) *routeService {
	return &routeService{
		DB:          db,
		RedisClient: redisClient,
		Adapter:     adapter,
		Ctx:         ctx,
	}
}

func (r *routeService) FindRoute(c *gin.Context) {
	var req dto.RouteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	resp, status := r.processFindRoute(c.Request.Context(), req)
	c.JSON(status, resp)
}

func (r *routeService) ListHistory(c *gin.Context) {
	allowedOrderFields := map[string]bool{
		"total_distance_m": true,
		"total_duration_s": true,
		"created_at":       true,
	}
	omitFields := []string{"start_hint", "end_hint", "user_id", "deleted_at"}

	pg := dto.PaginationFromRequest(c)
	orderBy := dto.OrderByFromRequest(c, allowedOrderFields)

	var items []dto.RouteHistoryResp
	r.DB.Model(&models.RouteHistory{}).Scopes(database.Paginate(pg)).Order(orderBy).Omit(omitFields...).Find(&items)
	r.DB.Model(&models.RouteHistory{}).Count(&pg.Total)

	c.JSON(http.StatusOK, dto.Response{
		Success: true,
		Data: map[string]any{
			"items":    items,
			"metadata": pg,
		},
	})
}

func (r *routeService) processFindRoute(ctx context.Context, req dto.RouteReq) (dto.Response, int) {
	raw, err := r.Adapter.FetchRoute(ctx, routePath(req), defaultParams())
	if err != nil {
		log.Printf("[Adapter ERROR] %v", err)
		return dto.Response{
			Success: false,
			Message: "Internal server error",
		}, http.StatusInternalServerError
	}

	result := adapter.ParseOSRMResponse(raw)

	if result.IsOK() {
		r.storeRouteHistory(req, raw)
	}

	return adapter.ToHTTPResponse(result)
}

func (r *routeService) storeRouteHistory(req dto.RouteReq, data map[string]any) {
	var distance, duration float64
	var startHint, endHint string
	var geometry map[string]any

	if routes, ok := data["routes"].([]any); ok && len(routes) > 0 {
		if firstRoute, ok := routes[0].(map[string]any); ok {
			if v, ok := firstRoute["distance"].(float64); ok {
				distance = v
			}
			if v, ok := firstRoute["duration"].(float64); ok {
				duration = v
			}
			if g, ok := firstRoute["geometry"].(map[string]any); ok {
				geometry = g
			}
			// todo save start hint and end hint
		}
	}
	if waypoints, ok := data["waypoints"].([]any); ok && len(waypoints) > 0 {
		if firstWaypoint, ok := waypoints[0].(map[string]any); ok {
			if v, ok := firstWaypoint["hint"].(string); ok {
				startHint = v
			}
		}
		if lastWaypoint, ok := waypoints[1].(map[string]any); ok {
			if v, ok := lastWaypoint["hint"].(string); ok {
				endHint = v
			}
		}
	}

	h := models.RouteHistory{
		StartLng:       req.PointA[0],
		StartLat:       req.PointA[1],
		EndLng:         req.PointB[0],
		EndLat:         req.PointB[1],
		StartHint:      startHint,
		EndHint:        endHint,
		TotalDistanceM: distance,
		TotalDurationS: duration,
		RouteGeoJSON:   geometry,
	}

	if err := r.DB.Create(&h).Error; err != nil {
		log.Printf("[DB] save route history failed: %v", err)
	}
}
