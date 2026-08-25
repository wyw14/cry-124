package position

import "math"

const earthRadiusMeters = 6371008.8

func DistanceMeters(lat1, lon1, lat2, lon2 float64) float64 {
	lat1Rad := radians(lat1)
	lat2Rad := radians(lat2)
	deltaLat := radians(lat2 - lat1)
	deltaLon := radians(lon2 - lon1)
	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) + math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusMeters * c
}

func radians(value float64) float64 {
	return value * math.Pi / 180
}

type Boundary struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	RadiusM   float64 `json:"radius_m"`
}

func (boundary Boundary) Contains(latitude, longitude float64) bool {
	return DistanceMeters(boundary.Latitude, boundary.Longitude, latitude, longitude) <= boundary.RadiusM
}

func TrackLength(points [][2]float64) float64 {
	if len(points) < 2 {
		return 0
	}
	var total float64
	for index := 1; index < len(points); index++ {
		total += DistanceMeters(points[index-1][0], points[index-1][1], points[index][0], points[index][1])
	}
	return total
}

func AccuracyAdjustedDistance(distance, accuracy float64) float64 {
	if accuracy <= 0 {
		return distance
	}
	adjusted := distance - accuracy
	if adjusted < 0 {
		return 0
	}
	return adjusted
}
