package tools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/rs/zerolog/log"
)

func IsWindowFocused(title string) (ok bool, err error) {
	var windowTitle string
	if windowTitle, err = GetActiveWindow(); err == nil {
		// Check if the active window name contains the title case insensitive
		ok = strings.Contains(strings.ToLower(windowTitle), strings.ToLower(title))
	}
	return
}

func RunOrFocus(title string) (err error) {
	if err = FocusWindow(title); err == nil {
		var ok bool
		if ok, err = IsWindowFocused(title); err == nil && !ok {
			log.Info().Str("Window", title).Msg("Starting Process")
			_, err = RunProcess(strings.ToLower(title))
		}
	}
	return
}

func FocusWindow(title string) (err error) {
	selector := "title:.*" + title + ".*"
	err = HyperDispatch(fmt.Sprintf("hl.dsp.focus({ window = %s })", strconv.Quote(selector)))
	return
}

func FocusWorkspace(id int) (err error) {
	err = HyperDispatch(fmt.Sprintf("hl.dsp.focus({ workspace = %d })", id))
	return
}

func FocusMonitor(id int) (err error) {
	err = HyperDispatch(fmt.Sprintf("hl.dsp.focus({ monitor = %d })", id))
	return
}

func GetActiveWindow() (title string, err error) {
	var window HyperWindow
	window, err = GetHyperWindow()
	title = window.Title
	return
}
