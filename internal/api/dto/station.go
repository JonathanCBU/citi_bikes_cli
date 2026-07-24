package dto

import "time"

const StationInfoUrl string = urlBaseEn + "station_information.json"

const StationStatusUrl string = urlBaseEn + "station_status.json"

type StationInfoResponse = GbfsResponse[StationInfoData]

type StationInfoData struct {
	Stations []StationInfo `json:"stations"`
}

type StationInfo struct {
	StationID            string              `json:"station_id"`
	Name                 []LocalizedText     `json:"name"`
	Lat                  float64             `json:"lat"`
	Lon                  float64             `json:"lon"`
	City                 string              `json:"city"`
	IsValetStation       bool                `json:"is_valet_station"`
	IsVirtualStation     bool                `json:"is_virtual_station"`
	IsChargingStation    bool                `json:"is_charging_station"`
	StationArea          GeoJSONMultiPolygon `json:"station_area"`
	Capacity             int                 `json:"capacity"`
	VehicleTypesCapacity []VehicleTypeCount  `json:"vehicle_types_capacity"`
}

type StationStatusResponse = GbfsResponse[StationStatusData]

type StationStatusData struct {
	Stations []StationStatus `json:"stations"`
}

type StationStatus struct {
	StationID             string                   `json:"station_id"`
	IsInstalled           bool                     `json:"is_installed"`
	IsRenting             bool                     `json:"is_renting"`
	IsReturning           bool                     `json:"is_returning"`
	LastReported          time.Time                `json:"last_reported"`
	NumDocksAvailable     int                      `json:"num_docks_available"`
	NumDocksDisabled      int                      `json:"num_docks_disabled"`
	VehicleDocksAvailable []VehicleTypeCount       `json:"vehicle_docks_available"`
	NumVehiclesAvailable  int                      `json:"num_vehicles_available"`
	NumVehiclesDisabled   int                      `json:"num_vehicles_disabled"`
	VehicleTypesAvailable []SingleVehicleTypeCount `json:"vehicle_types_available"`
}
