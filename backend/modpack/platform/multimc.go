package platform

import (
	"encoding/json"
	"fmt"
	"strings"
)

// MultiMC handles MultiMC and Prism Launcher instance exports. Their mod files
// are bundled in the archive, rather than listed as remote downloads.
type MultiMC struct{}

func (m *MultiMC) GetInfo(manifest map[string]any) (*ModpackInfo, error) {
	data, err := json.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal MultiMC manifest: %w", err)
	}
	var pack struct {
		FormatVersion int `json:"formatVersion"`
		Components    []struct {
			UID     string `json:"uid"`
			Version string `json:"version"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &pack); err != nil {
		return nil, fmt.Errorf("failed to parse MultiMC manifest: %w", err)
	}
	if pack.FormatVersion != 1 {
		return nil, fmt.Errorf("unsupported MultiMC formatVersion: %d", pack.FormatVersion)
	}
	info := &ModpackInfo{}
	seen := make(map[string]bool)
	for _, component := range pack.Components {
		if seen[component.UID] {
			return nil, fmt.Errorf("duplicate MultiMC component: %s", component.UID)
		}
		seen[component.UID] = true
		var loader string
		switch component.UID {
		case "net.minecraft":
			info.Minecraft = strings.TrimSpace(component.Version)
			continue
		case "net.minecraftforge":
			loader = "forge"
		case "net.neoforged":
			loader = "neoforge"
		case "net.fabricmc.fabric-loader":
			loader = "fabric-loader"
		case "org.lwjgl", "org.lwjgl3", "net.fabricmc.intermediary":
			continue // Launcher/runtime dependencies, not server mod loaders.
		default:
			return nil, fmt.Errorf("unsupported MultiMC component: %s", component.UID)
		}
		if info.Loader != "" {
			return nil, fmt.Errorf("multiple mod loaders in MultiMC manifest")
		}
		info.Loader = loader
		info.LoaderVersion = strings.TrimSpace(component.Version)
		if info.LoaderVersion == "" {
			return nil, fmt.Errorf("missing version for MultiMC component: %s", component.UID)
		}
	}
	if info.Minecraft == "" {
		return nil, fmt.Errorf("missing net.minecraft version in MultiMC manifest")
	}
	if info.Loader == "" {
		return nil, fmt.Errorf("no supported mod loader in MultiMC manifest (expected Forge, NeoForge or Fabric)")
	}
	// Older MultiMC Forge versions may include the Minecraft version prefix.
	if info.Loader == "forge" {
		info.LoaderVersion = strings.TrimPrefix(info.LoaderVersion, info.Minecraft+"-")
	}
	return info, nil
}

func (m *MultiMC) DownloadFile(_ map[string]any, _ string, _ func(total, completed int, name string)) error {
	return nil // Instance files are handled by the archive extraction phase.
}
