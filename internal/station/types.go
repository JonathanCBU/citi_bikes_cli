package station

import "time"

type StationDetails struct {
	StationID          string `json:"station_id"`
	Name               string `json:"name"`
	LastReported       int    `json:"last_reported"`
	Capacity           int    `json:"capacity"`
	NumDocksAvailable  int    `json:"num_docks_available"`
	NumDocksDisabled   int    `json:"num_docks_disabled"`
	NumBikesAvailable  int    `json:"num_bikes_available"`
	NumBikesDisabled   int    `json:"num_bikes_disabled"`
	NumEBikesAvailable int    `json:"num_ebikes_available"`
}

type StationsHeadline struct {
	LastUpdated time.Time `json:"last_updated"`
}
