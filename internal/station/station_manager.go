package station

import "github.com/JonathanCBU/citi_bike_cli/internal/api/dto"

type (
	DetailsMap map[string]StationDetails
)

type StationManagerSettings struct {
	zone          *string
	useActiveOnly bool
}

type StationManager struct {
	settings      *StationManagerSettings
	statusManager *StatusManager
	infoManager   *InfoManager
	MapById       DetailsMap
	MapByName     DetailsMap
	Headline      *StationsHeadline
}

func mapDetails(status StatusMapById, info InfoMapById) (DetailsMap, DetailsMap) {
	mapId := make(DetailsMap)
	mapName := make(DetailsMap)
	var station StationDetails
	for id, i := range info {
		if s, ok := status[id]; ok {
			station = StationDetails{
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
			mapId[station.StationID] = station
			mapName[station.Name] = station
		}
	}
	return mapId, mapName
}

func NewStationManager(rawInfo dto.StationInfoResponse, rawStatus dto.StationStatusResponse, useActiveOnly bool, zone *string) *StationManager {
	info := NewInfoManager(rawInfo, zone)
	i := info.All
	if zone != nil {
		i = info.InZone
	}

	status := NewStatusManager(rawStatus)
	s := status.All
	if useActiveOnly {
		s = status.Active
	}

	mapId, mapName := mapDetails(s, i)

	return &StationManager{
		settings: &StationManagerSettings{
			zone:          zone,
			useActiveOnly: useActiveOnly,
		},
		statusManager: status,
		infoManager:   info,
		MapById:       mapId,
		MapByName:     mapName,
		Headline: &StationsHeadline{
			LastUpdated: rawStatus.LastUpdated.Time,
		},
	}
}

func (m *StationManager) Refresh(rawStatus dto.StationStatusResponse, rawInfo dto.StationInfoResponse) {
	m.infoManager.Refresh(rawInfo, m.settings.zone)
	i := m.infoManager.All
	if m.settings.zone != nil {
		i = m.infoManager.InZone
	}

	m.statusManager.Refresh(rawStatus)
	s := m.statusManager.All
	if m.settings.useActiveOnly {
		s = m.statusManager.Active
	}

	mapId, mapName := mapDetails(s, i)

	m.MapById = mapId
	m.MapByName = mapName
}
