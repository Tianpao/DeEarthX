package modloader

import (
	"fmt"

	"dex/backend/modloader/platform"
	"dex/backend/utils"
)

func writeInstallScripts(loader XModloader, request InstallRequest) error {
	java, err := utils.JavaCommand()
	if err != nil {
		return err
	}
	if nf, ok := loader.(*platform.NeoForge); ok {
		if err := nf.WriteChinaScripts(); err != nil {
			if request.Mode == ModeManual {
				return fmt.Errorf("neoforge accelerated scripts failed: %w", err)
			}
			return err
		}
	}
	for _, script := range platform.InstallScripts(request.Loader, request.Minecraft, request.LoaderVersion, java, request.Mode == ModeStandalone) {
		err := utils.WriteScript(request.Path, script.Name, script.Content, script.Mode)
		// The original lightweight export ignored script write errors; standalone
		// installation returned them. Keep that distinction during consolidation.
		if err != nil && request.Mode == ModeStandalone {
			return err
		}
	}
	return nil
}
