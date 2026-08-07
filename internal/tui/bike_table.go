package tui

import (
	"log"
	"strconv"

	"charm.land/bubbles/v2/table"
	"github.com/JonathanCBU/citi_bike_cli/internal/station"
)

var bikeColumns = []column{
	{title: "Name", weight: 0.30, min: 12},
	{title: "Capacity", weight: 0.15, min: 10},
	{title: "Available Bikes", weight: 0.25, min: 16},
	{title: "Available E-Bikes", weight: 0.30, min: 18},
}

func convertBikeRow(s station.StationDetails) table.Row {
	return table.Row{
		s.Name,
		strconv.Itoa(s.Capacity),
		strconv.Itoa(s.NumBikesAvailable),
		strconv.Itoa(s.NumEBikesAvailable),
	}
}

func newBikeTable(stations []station.StationDetails) (TableView, error) {
	rows := make([]table.Row, len(stations))
	for i, s := range stations {
		rows[i] = convertBikeRow(s)
	}
	for _, v := range rows[2] {
		log.Print(v)
	}

	return newTableView(bikeColumns, rows)
}
