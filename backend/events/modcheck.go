package events

import (
	"dex/backend/dearth"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var modCheckApp *application.App

func SetApp(app *application.App) { modCheckApp = app }

func EmitModCheckProgress(progress dearth.FilterProgress) {
	if modCheckApp != nil {
		modCheckApp.Event.Emit("modcheck_progress", progress)
	}
}

func init() { application.RegisterEvent[dearth.FilterProgress]("modcheck_progress") }
