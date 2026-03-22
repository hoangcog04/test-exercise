package api

import (
	"fmt"

	"dana_map/pkg/dto"
)

func defaultParams() map[string]string {
	return map[string]string{
		"skip_waypoints": "false",
		"steps":          "false",
		"geometries":     "geojson",
		"overview":       "full",
	}
}

func routePath(req dto.RouteReq) string {
	return fmt.Sprintf("/%g,%g;%g,%g",
		req.PointA[0], req.PointA[1],
		req.PointB[0], req.PointB[1],
	)
}
