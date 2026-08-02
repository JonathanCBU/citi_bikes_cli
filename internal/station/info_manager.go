package station

import (
	"fmt"
	"strings"

	"github.com/JonathanCBU/citi_bike_cli/internal/api/dto"
	"github.com/JonathanCBU/citi_bike_cli/internal/geo"
)

type (
	InfoMapById map[string]dto.StationInfo
)

type InfoManager struct {
	raw    dto.StationInfoResponse
	Zone   *string
	All    InfoMapById
	InZone InfoMapById
}

func isInZone(i dto.StationInfo, z *string) (bool, error) {
	if z == nil {
		return false, fmt.Errorf("no zone provided")
	}
	n, ok := geo.Neighborhoods[strings.ToLower(*z)]
	if !ok {
		return false, fmt.Errorf("%s is not a valid zone", z)
	}
	return n.Bounds.Contains(i.Lat, i.Lon), nil
}

func mapInfoIds(data dto.StationInfoResponse, z *string) (InfoMapById, InfoMapById) {
	all := make(InfoMapById)
	inZone := make(InfoMapById)
	for _, i := range data.Data.Stations {
		if z != nil {
			if check, err := isInZone(i, z); err == nil && check {
				inZone[i.StationID] = i
			} else {
				fmt.Println(err)
			}
		}
		all[i.StationID] = i
	}
	return all, inZone
}

func NewInfoManager(raw dto.StationInfoResponse, zone *string) *InfoManager {
	all, inZone := mapInfoIds(raw, zone)
	return &InfoManager{
		raw:    raw,
		Zone:   zone,
		All:    all,
		InZone: inZone,
	}
}

func (i *InfoManager) Refresh(raw dto.StationInfoResponse, zone *string) {
	all, inZone := mapInfoIds(raw, zone)
	i.raw = raw
	i.Zone = zone
	i.All = all
	i.InZone = inZone
}
