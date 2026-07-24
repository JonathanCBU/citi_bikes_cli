package dto

const StationInfoUrl string = urlBaseEn + "station_information.json"

const StationStatusUrl string = urlBaseEn + "station_status.json"

type StationResponse interface {
	StationStatusResponse | StationInfoResponse
}

type StationInfoResponse = GbfsResponse[StationInfoData]

type StationInfoData struct {
	Stations []StationInfo `json:"stations"`
}

type StationInfo struct {
	StationID string  `json:"station_id"`
	Name      string  `json:"name"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	City      string  `json:"city"`
	Capacity  int     `json:"capacity"`
}

type StationStatusResponse = GbfsResponse[StationStatusData]

type StationStatusData struct {
	Stations []StationStatus `json:"stations"`
}

type StationStatus struct {
	StationID            string `json:"station_id"`
	LastReported         int    `json:"last_reported"`
	NumDocksAvailable    int    `json:"num_docks_available"`
	NumDocksDisabled     int    `json:"num_docks_disabled"`
	NumVehiclesAvailable int    `json:"num_bikes_available"`
	NumVehiclesDisabled  int    `json:"num_bikes_disabled"`
	IsRenting            int    `json:"is_renting"`
	IsInstalled          int    `json:"is_installed"`
	IsReturning          int    `json:"is_returning"`
}
