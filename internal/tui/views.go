package tui

import (
	"strconv"
)

type viewId int

type viewDef struct {
	id    viewId
	key   string
	label string
}

// views enum
const (
	allBikesId viewId = iota
	faveBikesId
)

// defined views
var (
	vAllBikes  = viewDef{allBikesId, "1", "All Bike Stations"}
	vFaveBikes = viewDef{faveBikesId, "2", "Favorite Bike Stations"}
)

// set of views
var views = []viewDef{vAllBikes, vFaveBikes}

type view struct {
	id    int
	key   string
	name  string
	model IModel
}

func newView(id int, name string, model IModel) *view {
	return &view{
		id:    id,
		key:   strconv.Itoa(id),
		name:  name,
		model: model,
	}
}

type viewsMap map[int]view

func addView(v *view, m viewsMap) {
	m[v.id] = *v
}
