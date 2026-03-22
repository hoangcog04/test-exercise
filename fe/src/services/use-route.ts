import { useMutation, useQueryClient } from "@tanstack/react-query"

import httpRequest from "@/lib/axios"

export interface CalculateRouteRequest {
  pointA: [number, number]
  pointB: [number, number]
}

export interface RouteResultPayload {
  routes: Route[]
  waypoints: Waypoint[]
}

export interface Route {
  distance: number
  duration: number
  geometry: Geometry
  legs: Leg[]
  weight: number
  weight_name: string
}

export interface Geometry {
  coordinates: Array<number[]>
  type: string
}

export interface Leg {
  distance: number
  duration: number
  steps: unknown[]
  summary: string
  weight: number
}

export interface Waypoint {
  distance: number
  hint: string
  location: number[]
  name: string
}

const calculateRoute = (
  params: CalculateRouteRequest
): Promise<RouteResultPayload> => {
  return httpRequest.post(`/api/v1/routes`, params)
}

export const useCalculateRoute = () => {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: calculateRoute,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["route-history"] })
    },
  })
}
