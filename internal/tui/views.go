package tui

type viewId int

const (
	allBikesId viewId = iota
	faveBikesId
)

type view struct {
	id    viewId
	key   string
	name  string
	model IModel
}

func newView(id viewId, key, name string, model IModel) *view {
	return &view{
		id:    id,
		key:   key,
		name:  name,
		model: model,
	}
}
