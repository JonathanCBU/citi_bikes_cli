package stations

import (
	"fmt"

	"github.com/JonathanCBU/citi_bike_cli/internal/api/dto"
	"github.com/JonathanCBU/citi_bike_cli/internal/geo"
)

type coords struct {
	Lat float64
	Lon float64
}

type station struct {
	Name                 string
	Loc                  *coords
	NumDocksAvailable    int
	NumDocksDisabled     int
	NumVehiclesAvailable int
	NumVehiclesDisabled  int
	Capacity             int
}

type InfoMapId map[string]dto.StationInfo

func filterInfoByZone(info dto.StationInfoResponse, zone string) (InfoMapId, error) {
	neighborhood, exists := geo.Neighborhoods[zone]
	if !exists {
		return nil, fmt.Errorf("%s is not a valid zone", zone)
	}
	infoMap := make(map[string]dto.StationInfo)
	for _, i := range info.Data.Stations {
		if neighborhood.Bounds.Contains(i.Lat, i.Lon) {
			infoMap[i.StationID] = i
		}
	}

	return infoMap, nil
}

func createStationsMap(status dto.StationStatusResponse, info InfoMapId) (map[string]*station, error) {
	stationsMap := make(map[string]*station)
	for _, s := range status.Data.Stations {
		if s.IsInstalled == 1 && s.IsRenting == 1 && s.IsReturning == 1 {
			i, exists := info[s.StationID]
			if exists {
				stationsMap[i.Name] = &station{
					Name: i.Name,
					Loc: &coords{
						Lat: i.Lat,
						Lon: i.Lon,
					},
					NumDocksAvailable:    s.NumDocksAvailable,
					NumVehiclesAvailable: s.NumVehiclesAvailable,
					NumVehiclesDisabled:  s.NumVehiclesDisabled,
					Capacity:             i.Capacity,
				}
			}
		}
	}
	return stationsMap, nil
}
