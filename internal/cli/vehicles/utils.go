package vehicles

import "github.com/JonathanCBU/citi_bike_cli/internal/api"

type VehicleTypesMapId map[string]string

func GetTypesMap() (VehicleTypesMapId, error) {
	typesMap := make(map[string]string)
	vTypes, err := api.ReadVehicleTypes()
	if err != nil {
		return nil, err
	}

	for _, t := range vTypes.Data.VehicleTypes {
		typesMap[t.VehicleTypeID] = t.PropulsionType
	}
	return typesMap, nil
}
