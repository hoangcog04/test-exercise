import { useMemo, useState } from "react"
import { useCalculateRoute } from "@/services/use-route"
import { useRouteHistory } from "@/services/use-route-history"
import type { LatLngTuple } from "leaflet"
import {
  MapContainer,
  Marker,
  Polyline,
  Popup,
  TileLayer,
  useMapEvents,
} from "react-leaflet"

import { Button } from "@/components/ui/button"

type MapClickHandlerProps = {
  onPointSelect: (lat: number, lng: number) => void
}
const MapClickHandler = ({ onPointSelect }: MapClickHandlerProps) => {
  useMapEvents({
    click: (e) => {
      onPointSelect(e.latlng.lat, e.latlng.lng)
    },
  })
  return null
}

const defaultPosition = [16.0544, 108.2022] as LatLngTuple

const formatDistance = (meters?: number | null) => {
  if (!Number.isFinite(meters)) return "--"
  if ((meters as number) < 1000) return `${Math.round(meters as number)} m`
  return `${((meters as number) / 1000).toFixed(2)} km`
}

const formatDuration = (seconds?: number | null) => {
  if (!Number.isFinite(seconds)) return "--"
  const total = Math.round(seconds as number)
  if (total < 60) return `${total} s`
  const mins = Math.round(total / 60)
  if (mins < 60) return `${mins} min`
  const hrs = Math.floor(mins / 60)
  const rem = mins % 60
  return rem ? `${hrs} h ${rem} min` : `${hrs} h`
}

export default function MapPage() {
  const [pointA, setPointA] = useState<LatLngTuple | null>(null)
  const [pointB, setPointB] = useState<LatLngTuple | null>(null)
  const [routeCoords, setRouteCoords] = useState<LatLngTuple[] | null>(null)
  const [routeMeta, setRouteMeta] = useState<{
    distance: number | null
    duration: number | null
  } | null>(null)

  const { mutate, isPending } = useCalculateRoute()
  const {
    data: historyData,
    isLoading: isLoadingHistory,
    isError: isHistoryError,
  } = useRouteHistory()

  const historyItems = historyData?.items ?? []

  const hint = !pointA
    ? "Click bản đồ để chọn điểm A"
    : !pointB
      ? "Click bản đồ để chọn điểm B"
      : "Sẵn sàng tính tuyến đường"

  const handlePointSelect = (lat: number, lng: number) => {
    if (isPending) return

    if (!pointA) {
      setPointA([lat, lng])
      setRouteCoords(null)
      setRouteMeta(null)
    } else if (!pointB) {
      setPointB([lat, lng])
      setRouteCoords(null)
      setRouteMeta(null)
    } else {
      setPointA([lat, lng])
      setPointB(null)
      setRouteCoords(null)
      setRouteMeta(null)
    }
  }

  const handleCalculateRoute = () => {
    if (!pointA || !pointB) {
      return
    }
    mutate(
      {
        pointA: [pointA[1], pointA[0]],
        pointB: [pointB[1], pointB[0]],
      },
      {
        onSuccess: (data) => {
          if (!data?.routes?.length) {
            setRouteCoords(null)
            setRouteMeta(null)
            return
          }

          const route0 = data.routes[0]
          setRouteMeta({
            distance: Number.isFinite(route0?.distance)
              ? route0.distance
              : null,
            duration: Number.isFinite(route0?.duration)
              ? route0.duration
              : null,
          })

          const coords = route0?.geometry?.coordinates
          if (!Array.isArray(coords)) {
            setRouteCoords(null)
            setRouteMeta(null)
            return
          }

          const latLngs = coords
            .filter((c) => Array.isArray(c) && c.length >= 2)
            .map((c) => [Number(c[1]), Number(c[0])] as LatLngTuple)
            .filter((p) => Number.isFinite(p[0]) && Number.isFinite(p[1]))

          setRouteCoords(latLngs.length ? latLngs : null)
        },
        onError: (error) => {
          console.error(error)
        },
      }
    )
  }

  const handleReset = () => {
    setPointA(null)
    setPointB(null)
    setRouteCoords(null)
    setRouteMeta(null)
  }

  const handleSelectHistory = (item: {
    start_lat: number
    start_lng: number
    end_lat: number
    end_lng: number
    total_distance_m: number
    total_duration_s: number
    route_geojson?: { coordinates?: Array<number[]>; type?: string } | null
  }) => {
    const { start_lat, start_lng, end_lat, end_lng } = item
    setPointA([start_lat, start_lng])
    setPointB([end_lat, end_lng])

    setRouteMeta({
      distance: Number.isFinite(item.total_distance_m)
        ? item.total_distance_m
        : null,
      duration: Number.isFinite(item.total_duration_s)
        ? item.total_duration_s
        : null,
    })

    const coords = item.route_geojson?.coordinates
    if (Array.isArray(coords)) {
      const latLngs = coords
        .filter((c) => Array.isArray(c) && c.length >= 2)
        .map((c) => [Number(c[1]), Number(c[0])] as LatLngTuple)
        .filter((p) => Number.isFinite(p[0]) && Number.isFinite(p[1]))

      setRouteCoords(latLngs.length ? latLngs : null)
    } else {
      setRouteCoords(null)
    }
  }

  const polylinePositions = useMemo(() => routeCoords ?? [], [routeCoords])

  return (
    <div className="relative h-screen w-full">
      <MapContainer
        center={defaultPosition}
        zoom={14}
        scrollWheelZoom={true}
        className="z-10 h-full w-full"
      >
        <TileLayer url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png" />
        <MapClickHandler onPointSelect={handlePointSelect} />
        {polylinePositions.length > 0 && (
          <Polyline
            positions={polylinePositions}
            pathOptions={{ color: "#2563eb", weight: 5 }}
          />
        )}
        {pointA && (
          <Marker position={pointA}>
            <Popup>
              <strong>Điểm A</strong>
              <br />
              {pointA[0].toFixed(5)}, {pointA[1].toFixed(5)}
            </Popup>
          </Marker>
        )}
        {pointB && (
          <Marker position={pointB}>
            <Popup>
              <strong>Điểm B</strong>
              <br />
              {pointB[0].toFixed(5)}, {pointB[1].toFixed(5)}
            </Popup>
          </Marker>
        )}
      </MapContainer>

      <div className="absolute right-4 top-4 z-50 flex w-64 flex-col gap-2 rounded-xl bg-white p-4 shadow-lg">
        <p className="text-xs text-gray-500">{hint}</p>
        <div className="flex flex-col gap-1 text-sm">
          <div className="flex items-center gap-2">
            <span className="flex h-5 w-5 items-center justify-center rounded-full bg-blue-600 text-xs font-bold text-white">
              A
            </span>
            <span className="text-gray-700">
              {pointA
                ? `${pointA[0].toFixed(4)}, ${pointA[1].toFixed(4)}`
                : "Chưa chọn"}
            </span>
          </div>
          <div className="flex items-center gap-2">
            <span className="flex h-5 w-5 items-center justify-center rounded-full bg-red-500 text-xs font-bold text-white">
              B
            </span>
            <span className="text-gray-700">
              {pointB
                ? `${pointB[0].toFixed(4)}, ${pointB[1].toFixed(4)}`
                : "Chưa chọn"}
            </span>
          </div>
        </div>
        <div className="rounded-lg bg-slate-50 px-3 py-2">
          <div className="text-xs font-medium text-slate-600">
            Thông tin tuyến đường
          </div>
          <div className="mt-1 grid grid-cols-2 gap-2 text-sm">
            <div className="flex flex-col">
              <span className="text-xs text-slate-500">Distance</span>
              <span className="font-semibold text-slate-800">
                {formatDistance(routeMeta?.distance)}
              </span>
            </div>
            <div className="flex flex-col">
              <span className="text-xs text-slate-500">Duration</span>
              <span className="font-semibold text-slate-800">
                {formatDuration(routeMeta?.duration)}
              </span>
            </div>
          </div>
        </div>
        <div className="max-h-56 overflow-y-auto rounded-lg border border-slate-100 px-3 py-2">
          <div className="mb-1 flex items-center justify-between text-xs font-medium text-slate-600">
            <span>Lịch sử gần đây</span>
            {isLoadingHistory && (
              <span className="text-[10px] text-slate-400">Đang tải...</span>
            )}
            {isHistoryError && (
              <span className="text-[10px] text-red-500">Lỗi tải lịch sử</span>
            )}
          </div>
          <div className="space-y-1.5 text-xs">
            {historyItems && historyItems.length ? (
              historyItems.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  onClick={() =>
                    handleSelectHistory({
                      start_lat: item.start_lat,
                      start_lng: item.start_lng,
                      end_lat: item.end_lat,
                      end_lng: item.end_lng,
                      total_distance_m: item.total_distance_m,
                      total_duration_s: item.total_duration_s,
                      route_geojson: item.route_geojson as {
                        coordinates?: Array<number[]>
                        type?: string
                      } | null,
                    })
                  }
                  className="w-full rounded-md bg-slate-50 p-2 text-left transition hover:bg-slate-100"
                >
                  <div className="flex items-center justify-between">
                    <span className="font-semibold text-slate-800">
                      {formatDistance(item.total_distance_m)}
                    </span>
                    <span className="text-[10px] text-slate-500">
                      {formatDuration(item.total_duration_s)}
                    </span>
                  </div>
                  <div className="mt-1 text-[10px] text-slate-500">
                    A: {item.start_lat.toFixed(4)}, {item.start_lng.toFixed(4)}
                    <br />
                    B: {item.end_lat.toFixed(4)}, {item.end_lng.toFixed(4)}
                  </div>
                </button>
              ))
            ) : (
              <div className="text-[11px] text-slate-400">
                Chưa có lịch sử tuyến đường.
              </div>
            )}
          </div>
        </div>
        <div className="flex gap-2">
          <Button
            onClick={handleCalculateRoute}
            disabled={!pointA || !pointB || isPending}
            className="flex-1"
            size="sm"
          >
            {isPending ? "Đang tính..." : "Tính tuyến đường"}
          </Button>
          <Button onClick={handleReset} variant="outline" size="sm">
            Reset
          </Button>
        </div>
      </div>
    </div>
  )
}
