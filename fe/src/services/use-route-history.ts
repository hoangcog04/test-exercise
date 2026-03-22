import { useQuery } from "@tanstack/react-query"

import httpRequest from "@/lib/axios"

export interface RouteHistoryItem {
  id: number
  created_at: string
  updated_at: string
  deleted_at?: string | null
  user_id?: number | null
  start_lat: number
  start_lng: number
  end_lat: number
  end_lng: number
  total_distance_m: number
  total_duration_s: number
  route_geojson?: { coordinates?: Array<number[]>; type?: string } | null
}

export interface RouteHistoryListPayload {
  items: RouteHistoryItem[]
  metadata: {
    page: number
    limit: number
    offset: number
    total: number
  }
}

const fetchRouteHistory = async (params?: {
  limit?: number
  page?: number
  ordering?: string
}): Promise<RouteHistoryListPayload> => {
  const searchParams = new URLSearchParams()
  if (params?.limit != null) searchParams.set("limit", String(params.limit))
  if (params?.page != null) searchParams.set("page", String(params.page))
  if (params?.ordering != null)
    searchParams.set("ordering", String(params.ordering))

  const qs = searchParams.toString()
  const url = `/api/v1/routes/history${qs ? `?${qs}` : ""}`

  return httpRequest.get(url)
}

export const useRouteHistory = (params?: {
  page?: number
  limit?: number
  ordering?: string
}) => {
  return useQuery({
    queryKey: ["route-history", params],
    queryFn: () => fetchRouteHistory(params),
  })
}
