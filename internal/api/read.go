package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/JonathanCBU/citi_bike_cli/internal/api/dto"
)

func readFeed[T dto.GbfsType](feedUrl string) (*T, error) {
	var feed T

	resp, err := http.Get(feedUrl)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(body, &feed)
	if err != nil {
		return nil, err
	}
	return &feed, nil
}

func ReadGbfs() (*dto.FeedsResponse, error) {
	obj, err := readFeed[dto.FeedsResponse](dto.FeedsUrl)
	if err != nil {
		return nil, err
	}
	obj.Url = dto.FeedsUrl
	return obj, nil
}

func ReadStationInfo() (*dto.StationInfoResponse, error) {
	obj, err := readFeed[dto.StationInfoResponse](dto.StationInfoUrl)
	if err != nil {
		return nil, err
	}
	obj.Url = dto.StationInfoUrl
	return obj, nil
}

func ReadStationStatus() (*dto.StationStatusResponse, error) {
	obj, err := readFeed[dto.StationStatusResponse](dto.StationStatusUrl)
	if err != nil {
		return nil, err
	}
	obj.Url = dto.StationStatusUrl
	return obj, nil
}

func ReadVehicleTypes() (*dto.VehicleTypesResponse, error) {
	obj, err := readFeed[dto.VehicleTypesResponse](dto.VehicleTypesUrl)
	if err != nil {
		return nil, err
	}
	obj.Url = dto.VehicleTypesUrl
	return obj, nil
}
