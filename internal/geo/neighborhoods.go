package geo

type BoundingBox struct {
	MinLat, MaxLat float64
	MinLon, MaxLon float64
}

func (b BoundingBox) Contains(lat, lon float64) bool {
	return lat >= b.MinLat && lat <= b.MaxLat &&
		lon >= b.MinLon && lon <= b.MaxLon
}

type Neighborhood struct {
	Borough string
	Bounds  BoundingBox
}

var neighborhoodOrder = []string{
	// --- manhattan ---
	"financial district", "tribeca", "soho", "chinatown", "lower east side",
	"greenwich village", "east village", "chelsea", "gramercy/flatiron",
	"midtown", "upper west side", "upper east side", "harlem", "washington heights",

	// --- brooklyn ---
	"dumbo", "brooklyn heights", "williamsburg", "greenpoint", "bushwick",
	"bed-stuy", "crown heights", "park slope", "fort greene", "bay ridge",

	// --- queens ---
	"long island city", "astoria", "sunnyside",

	// --- bronx ---
	"mott haven", "south bronx",
}

var Neighborhoods = map[string]Neighborhood{
	// --- manhattan ---
	"financial district": {"manhattan", BoundingBox{40.700, 40.712, -74.020, -74.005}},
	"tribeca":            {"manhattan", BoundingBox{40.712, 40.720, -74.013, -74.005}},
	"soho":               {"manhattan", BoundingBox{40.720, 40.728, -74.005, -73.995}},
	"chinatown":          {"manhattan", BoundingBox{40.714, 40.719, -73.999, -73.990}},
	"lower east side":    {"manhattan", BoundingBox{40.715, 40.723, -73.995, -73.978}},
	"greenwich village":  {"manhattan", BoundingBox{40.728, 40.735, -74.005, -73.995}},
	"east village":       {"manhattan", BoundingBox{40.722, 40.732, -73.995, -73.978}},
	"chelsea":            {"manhattan", BoundingBox{40.740, 40.750, -74.010, -73.995}},
	"gramercy/flatiron":  {"manhattan", BoundingBox{40.735, 40.744, -73.995, -73.983}},
	"midtown":            {"manhattan", BoundingBox{40.744, 40.762, -74.005, -73.968}},
	"upper west side":    {"manhattan", BoundingBox{40.775, 40.800, -73.988, -73.968}},
	"upper east side":    {"manhattan", BoundingBox{40.762, 40.785, -73.968, -73.945}},
	"harlem":             {"manhattan", BoundingBox{40.800, 40.825, -73.958, -73.935}},
	"washington heights": {"manhattan", BoundingBox{40.825, 40.865, -73.945, -73.925}},

	// --- brooklyn ---
	"dumbo":            {"brooklyn", BoundingBox{40.700, 40.705, -73.995, -73.985}},
	"brooklyn heights": {"brooklyn", BoundingBox{40.693, 40.703, -73.999, -73.990}},
	"williamsburg":     {"brooklyn", BoundingBox{40.705, 40.725, -73.965, -73.940}},
	"greenpoint":       {"brooklyn", BoundingBox{40.723, 40.735, -73.960, -73.940}},
	"bushwick":         {"brooklyn", BoundingBox{40.695, 40.710, -73.925, -73.900}},
	"bed-stuy":         {"brooklyn", BoundingBox{40.680, 40.695, -73.945, -73.920}},
	"crown heights":    {"brooklyn", BoundingBox{40.665, 40.680, -73.955, -73.935}},
	"park slope":       {"brooklyn", BoundingBox{40.665, 40.680, -73.985, -73.970}},
	"fort greene":      {"brooklyn", BoundingBox{40.688, 40.698, -73.980, -73.965}},
	"bay ridge":        {"brooklyn", BoundingBox{40.620, 40.640, -74.035, -74.015}},

	// --- queens ---
	"long island city": {"queens", BoundingBox{40.740, 40.755, -73.960, -73.940}},
	"astoria":          {"queens", BoundingBox{40.760, 40.775, -73.935, -73.910}},
	"sunnyside":        {"queens", BoundingBox{40.740, 40.750, -73.925, -73.910}},

	// --- bronx ---
	"mott haven":  {"bronx", BoundingBox{40.800, 40.815, -73.930, -73.910}},
	"south bronx": {"bronx", BoundingBox{40.800, 40.830, -73.910, -73.880}},
}

func FindNeighborhood(lat, lon float64) *string {
	for _, name := range neighborhoodOrder {
		if Neighborhoods[name].Bounds.Contains(lat, lon) {
			return &name
		}
	}
	return nil
}

func FindBorough(lat, lon float64) *string {
	for _, name := range neighborhoodOrder {
		if n, ok := Neighborhoods[name]; ok && n.Bounds.Contains(lat, lon) {
			return &n.Borough
		}
	}
	return nil
}
