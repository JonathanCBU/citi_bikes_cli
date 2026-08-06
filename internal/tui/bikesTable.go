package tui

import "charm.land/bubbles/v2/table"

type bikesTable struct {
	table table.Model
}

var bikesCols = []colSpec{
	{Title: "Name", Weight: 0.30, Min: 12},
	{Title: "Capacity", Weight: 0.15, Min: 10},
	{Title: "Available Bikes", Weight: 0.25, Min: 16},
	{Title: "Available E-Bikes", Weight: 0.30, Min: 18},
}

