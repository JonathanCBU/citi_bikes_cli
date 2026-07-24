package dto

const (
	urlBase   string = "https://gbfs.lyft.com/gbfs/2.3/"
	bkn       string = "bkn/"
	english   string = "en/"
	urlBaseEn string = urlBase + bkn + english
)

type GbfsType interface {
	FeedsResponse | StationInfoResponse
}

type GbfsResponse[T any] struct {
	LastUpdated int    `json:"last_updated"`
	TTL         int    `json:"ttl"`
	Version     string `json:"version"`
	Data        T      `json:"data"`
}

// LocalizedText is used anywhere GBFS provides text in multiple
// languages, e.g. station "name".
type LocalizedText struct {
	Text     string `json:"text"`
	Language string `json:"language"`
}

type GeoJSONMultiPolygon struct {
	Type        string          `json:"type"`
	Coordinates [][][][]float64 `json:"coordinates"`
}
