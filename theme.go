package main

import (
	"errors"
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

type Theme struct {
	Name       string
	Background string
	Text       string
	Played     string
	Unplayed   string
	Heat       []string
	custom     bool
}

var themes = []Theme{
	{
		Name:       "Sunset",
		Background: "#0d0b12",
		Text:       "#ffffff",
		Played:     "#f0697d",
		Unplayed:   "#523062",
		Heat:       []string{"#1c1030", "#541c6e", "#aa2d78", "#f05f64", "#fdaa73", "#fcf0b4"},
	},
	{
		Name:       "Ocean",
		Background: "#070d16",
		Text:       "#f0faff",
		Played:     "#3cb4be",
		Unplayed:   "#1e4664",
		Heat:       []string{"#0a1a32", "#0c3c6c", "#126e96", "#289fa8", "#6eccb4", "#d6f6de"},
	},
	{
		Name:       "Forest",
		Background: "#0a100c",
		Text:       "#f8fff0",
		Played:     "#a0c846",
		Unplayed:   "#2d5032",
		Heat:       []string{"#12241a", "#1c4a2c", "#38752e", "#76a034", "#bccc58", "#f8f2c4"},
	},
	{
		Name:       "Mono",
		Background: "#0c0c0d",
		Text:       "#ffffff",
		Played:     "#d2d2d6",
		Unplayed:   "#4a4a4e",
		Heat:       []string{"#1c1c1e", "#3e3e42", "#68686c", "#96969a", "#c8c8cc", "#fafafc"},
	},
	{
		Name:       "Light",
		Background: "#f7f5f1",
		Text:       "#1e1628",
		Played:     "#a03c78",
		Unplayed:   "#cdbed2",
		Heat:       []string{"#e8dfea", "#d2b4d2", "#c07ea8", "#a84678", "#742058", "#380c3c"},
	},
}

func useTheme(t Theme) error {
	if len(t.Heat) < 2 {
		return errors.New("a theme needs at least 2 heat colors")
	}

	var failed error
	parse := func(text string) color.RGBA {
		clr, err := parseColor(text)
		if err != nil && failed == nil {
			failed = err
		}
		return clr
	}

	background, foreground := parse(t.Background), parse(t.Text)
	played, unplayed := parse(t.Played), parse(t.Unplayed)
	var steps []color.RGBA
	for _, step := range t.Heat {
		steps = append(steps, parse(step))
	}
	if failed != nil {
		return failed
	}

	backgroundColor = background
	brightColor = foreground
	inkColor = inkOn(background)
	gridColor = fade(foreground, 18)
	labelColor = fade(foreground, 130)
	peakColor = fade(foreground, 150)
	playedColor = played
	unplayedColor = unplayed
	heat = steps
	return nil
}

// reads color like hex code
func parseColor(text string) (color.RGBA, error) {
	digits, found := strings.CutPrefix(text, "#")
	value, err := strconv.ParseUint(digits, 16, 32)
	if !found || len(digits) != 6 || err != nil {
		return color.RGBA{}, fmt.Errorf("%q is not a color like #f05f64", text)
	}
	return color.RGBA{uint8(value >> 16), uint8(value >> 8), uint8(value), 255}, nil
}

// makes color see-through. 0 (invis) - 255 (solid)
func fade(clr color.RGBA, alpha uint8) color.NRGBA {
	return color.NRGBA{clr.R, clr.G, clr.B, alpha}
}

func findTheme(name string) int {
	for i, t := range themes {
		if t.Name == name {
			return i
		}
	}
	return 0
}

func (a *App) nextTheme() error {
	for step := 1; step <= len(themes); step++ {
		if a.setTheme((a.theme + step) % len(themes)) {
			break
		}
	}
	a.centerMenu()
	return nil
}

func (a *App) setTheme(position int) bool {
	a.closeEditor()
	theme := themes[position]
	if err := useTheme(theme); err != nil {
		a.show("Broken theme: " + err.Error())
		return false
	}
	a.theme = position
	a.view.gradient = nil
	a.show("Theme : " + theme.Name)

	a.rememberTheme()
	return true
}

// rememberTheme saves which theme to start with next time
func (a *App) rememberTheme() {
	a.settings.Theme = themes[a.theme].Name
	if err := a.settings.save(); err != nil {
		a.show("Could not save the theme: " + err.Error())
	}
}
