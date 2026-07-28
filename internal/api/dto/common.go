package dto

import (
	"encoding/json"
	"time"
)

const (
	urlBase   string = "https://gbfs.lyft.com/gbfs/2.3/"
	bkn       string = "bkn/"
	english   string = "en/"
	urlBaseEn string = urlBase + bkn + english
)

type GbfsType interface {
	FeedsResponse | StationResponse | VehicleResponse
}

type GbfsTimestamp struct{ time.Time }

func (cd *GbfsTimestamp) UnmarshalJSON(b []byte) error {
	var timestamp int64
	if err := json.Unmarshal(b, &timestamp); err != nil {
		return err
	}

	// If your epoch is in seconds, use time.Unix
	cd.Time = time.Unix(timestamp, 0)

	// Note: If your epoch is in MILLISECONDS instead, use:
	// et.Time = time.UnixMilli(timestamp)

	return nil
}

type GbfsResponse[T any] struct {
	LastUpdated GbfsTimestamp `json:"last_updated"`
	TTL         int           `json:"ttl"`
	Version     string        `json:"version"`
	Data        T             `json:"data"`
	Url         string        `json:"-"`
}
