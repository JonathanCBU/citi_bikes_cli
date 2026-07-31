package station

import "github.com/JonathanCBU/citi_bike_cli/internal/api/dto"

type (
	StatusMapById map[string]dto.StationStatus
)

type StatusManager struct {
	raw    dto.StationStatusResponse
	All    StatusMapById
	Active StatusMapById
}

func isActiveStatus(s dto.StationStatus) bool {
	return s.IsInstalled == 0 || s.IsRenting == 0 || s.IsReturning == 0
}

func mapStatusIds(data dto.StationStatusResponse) (StatusMapById, StatusMapById) {
	all := make(StatusMapById)
	active := make(StatusMapById)
	for _, s := range data.Data.Stations {
		// check if station can be used
		if isActiveStatus(s) {
			active[s.StationID] = s
		}

		// collect all into larger map
		all[s.StationID] = s
	}
	return all, active
}

func NewStatusManager(raw dto.StationStatusResponse) *StatusManager {
	all, active := mapStatusIds(raw)
	return &StatusManager{
		raw:    raw,
		All:    all,
		Active: active,
	}
}

func (s *StatusManager) Refresh(raw dto.StationStatusResponse) {
	all, active := mapStatusIds(raw)
	s.raw = raw
	s.All = all
	s.Active = active
}
