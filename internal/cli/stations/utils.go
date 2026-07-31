package stations

import (
	"fmt"

	"github.com/JonathanCBU/citi_bike_cli/internal/api"
	"github.com/JonathanCBU/citi_bike_cli/internal/api/dto"
	"github.com/JonathanCBU/citi_bike_cli/internal/geo"
)

type (
	InfoMapId      map[string]dto.StationInfo
	StatusMapId    map[string]dto.StationStatus
	DetailsMapId   map[string]dto.StationDetails
	DetailsMapName map[string]dto.StationDetails
)

func ActiveStationStatusMap(statuses []dto.StationStatus) (StatusMapId, error) {
	statusMap := make(StatusMapId)
	for _, s := range statuses {
		if s.IsInstalled == 0 || s.IsRenting == 0 || s.IsReturning == 0 {
			continue
		}
		statusMap[s.StationID] = s
	}
	return statusMap, nil
}

func AllInfoMap(info []dto.StationInfo) (InfoMapId, error) {
	infoMap := make(InfoMapId)
	for _, i := range info {
		infoMap[i.StationID] = i
	}
	return infoMap, nil
}

func InfoInZone(info []dto.StationInfo, zone string) (InfoMapId, error) {
	neighborhood, exists := geo.Neighborhoods[zone]
	if !exists {
		return nil, fmt.Errorf("%s is not a valid zone", zone)
	}
	infoMap := make(InfoMapId)
	for _, i := range info {
		if neighborhood.Bounds.Contains(i.Lat, i.Lon) {
			infoMap[i.StationID] = i
		}
	}
	return infoMap, nil
}

func EnrichStationDetails(info InfoMapId, status StatusMapId) (DetailsMapId, error) {
	detailsMap := make(DetailsMapId)
	for id, i := range info {
		if s, ok := status[id]; ok {
			detailsMap[id] = dto.StationDetails{
				StationID:          id,
				Name:               i.Name,
				LastReported:       s.LastReported,
				Capacity:           i.Capacity,
				NumDocksAvailable:  s.NumDocksAvailable,
				NumDocksDisabled:   s.NumDocksDisabled,
				NumBikesAvailable:  s.NumBikesAvailable,
				NumBikesDisabled:   s.NumBikesDisabled,
				NumEBikesAvailable: s.NumEBikesAvailable,
			}
		}
	}
	return detailsMap, nil
}

func GetDetailsNameMap(info InfoMapId, status StatusMapId) (DetailsMapName, error) {
	detailsMap := make(DetailsMapName)
	for id, i := range info {
		if s, ok := status[id]; ok {
			detailsMap[i.Name] = dto.StationDetails{
				StationID:          id,
				Name:               i.Name,
				LastReported:       s.LastReported,
				Capacity:           i.Capacity,
				NumDocksAvailable:  s.NumDocksAvailable,
				NumDocksDisabled:   s.NumDocksDisabled,
				NumBikesAvailable:  s.NumBikesAvailable,
				NumBikesDisabled:   s.NumBikesDisabled,
				NumEBikesAvailable: s.NumEBikesAvailable,
			}
		}
	}
	return detailsMap, nil
}

func DistillDetails(zone *string) (DetailsMapName, *dto.StationsHeadline, error) {
	status, err := api.ReadStationStatus()
	if err != nil {
		return nil, nil, err
	}

	active, err := ActiveStationStatusMap(status.Data.Stations)
	if err != nil {
		return nil, nil, err
	}

	info, err := api.ReadStationInfo()
	if err != nil {
		return nil, nil, err
	}

	var infoMap InfoMapId
	if zone != nil {
		infoMap, err = InfoInZone(info.Data.Stations, *zone)
		if err != nil {
			return nil, nil, err
		}
	} else {
		infoMap, err = AllInfoMap(info.Data.Stations)
		if err != nil {
			return nil, nil, err
		}
	}

	details, err := GetDetailsNameMap(infoMap, active)
	if err != nil {
		return nil, nil, err
	}

	headline := &dto.StationsHeadline{
		LastUpdated: status.LastUpdated,
	}

	return details, headline, nil
}
