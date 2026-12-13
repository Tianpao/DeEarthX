package wails

import (
	"dex/backend/checker"
	"dex/backend/modloader"
	"dex/backend/modpack"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var appInstance *application.App

func SetApp(app *application.App) { appInstance = app }
func emitEvent(name string, data any) {
	if appInstance != nil {
		appInstance.Event.Emit(name, data)
	}
}
func init() {
	application.RegisterEvent[checker.FilterProgress]("modcheck_progress")
	application.RegisterEvent[modpack.PackErrorEvent]("pack_filter_error")
	// Server install events
	application.RegisterEvent[modloader.ServerInstallStartEvent]("server_install_start")
	application.RegisterEvent[modloader.ServerInstallStepEvent]("server_install_step")
	application.RegisterEvent[modloader.ServerInstallProgressEvent]("server_install_progress")
	application.RegisterEvent[modloader.ServerInstallCompleteEvent]("server_install_complete")
	application.RegisterEvent[modloader.ServerInstallErrorEvent]("server_install_error")

	// Modpack processing events
	application.RegisterEvent[modpack.PackStartEvent]("pack_start")
	application.RegisterEvent[modpack.PackStepEvent]("pack_step")
	application.RegisterEvent[modpack.PackProgressEvent]("pack_progress")
	application.RegisterEvent[modpack.PackDownloadProgressEvent]("pack_download_progress")
	application.RegisterEvent[modpack.PackFilterStartEvent]("pack_filter_start")
	application.RegisterEvent[modpack.PackFilterProgressEvent]("pack_filter_progress")
	application.RegisterEvent[modpack.PackFilterCompleteEvent]("pack_filter_complete")
	application.RegisterEvent[modpack.PackCompleteEvent]("pack_complete")
	application.RegisterEvent[modpack.PackErrorEvent]("pack_error")
}
