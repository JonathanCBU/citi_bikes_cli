package dto

const VehicleTypesUrl string = urlBaseEn + "vehicle_types.json"

type VehicleResponse interface {
	VehicleTypesResponse
}

type VehicleTypesResponse = GbfsResponse[VehicleTypesData]

type VehicleTypesData struct {
	VehicleTypes []VehicleType `json:"vehicle_types"`
}

type VehicleType struct {
	VehicleTypeID  string `json:"vehicle_type_id"`
	FormFactor     string `json:"form_factor"`
	PropulsionType string `json:"propulsion_type"`
}
