// Package config helps w/ making presets for the user to choose from
package config

import "time"

type Preset struct {
	// for setting up the custom settings or options for the app
	Name  string
	Work  time.Duration
	Break time.Duration
}

var CustomPresets = []string{
	"What do you want to name your session: ",
	"How long do you want to work for: ",
	"How long do you want to break for: ",
}

var Presets = []Preset{
	// options for the user to select from
	{Name: "Short Sesh", Work: 20 * time.Minute, Break: 5 * time.Minute},
	{Name: "Quick Sesh", Work: 45 * time.Minute, Break: 10 * time.Minute},
	{Name: "Deep Sesh", Work: 60 * time.Minute, Break: 10 * time.Minute},
}
