package dto

type VehicleTypeCount struct {
	VehicleTypeIDs []string `json:"vehicle_type_ids"`
	Count          int      `json:"count"`
}

type SingleVehicleTypeCount struct {
	VehicleTypeID string `json:"vehicle_type_id"`
	Count         int    `json:"count"`
}
