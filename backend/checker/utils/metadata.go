package utils

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// extractModInfo extracts mod metadata files from a jar.
func extractModInfo(fileData []byte) []InfoFile {
	var infos []InfoFile
	r, err := zip.NewReader(bytes.NewReader(fileData), int64(len(fileData)))
	if err != nil {
		return infos
	}
	infoFiles := map[string]bool{
		"fabric.mod.json":     true,
		"mods.toml":           true,
		"neoforge.mods.toml":  true,
		"modrinth.index.json": true,
		"modrinth.json":       true,
		"quilt.mod.json":      true,
	}
	for _, f := range r.File {
		base := filepath.Base(f.Name)
		if infoFiles[base] && !f.FileInfo().IsDir() {
			data, err := readZipEntry(f)
			if err != nil {
				continue
			}
			infos = append(infos, InfoFile{Name: base, Data: string(data)})
		}
	}
	return infos
}

// ExtractModIDsFromInfos extracts mod IDs from info files.
func ExtractModIDsFromInfos(infos []InfoFile) []string {
	var modIDs []string
	for _, info := range infos {
		switch info.Name {
		case "fabric.mod.json":
			if id, ok := decodeMetadataJSON(info.Data)["id"].(string); ok && id != "" {
				modIDs = append(modIDs, id)
			}
		case "quilt.mod.json":
			var obj struct {
				Loader struct {
					ID string `json:"id"`
				} `json:"quilt_loader"`
			}
			if json.Unmarshal([]byte(info.Data), &obj) == nil && obj.Loader.ID != "" {
				modIDs = append(modIDs, obj.Loader.ID)
			}
		case "mods.toml", "neoforge.mods.toml":
			var obj struct {
				Mods []struct {
					ID string `toml:"modId"`
				} `toml:"mods"`
			}
			if toml.Unmarshal([]byte(info.Data), &obj) == nil {
				for _, mod := range obj.Mods {
					if mod.ID != "" {
						modIDs = append(modIDs, mod.ID)
					}
				}
			}
		case "modrinth.index.json", "modrinth.json":
			var obj struct {
				ProjectID string `json:"project_id"`
			}
			if json.Unmarshal([]byte(info.Data), &obj) == nil && obj.ProjectID != "" {
				modIDs = append(modIDs, obj.ProjectID)
			}
		}
	}
	return modIDs
}

// ExtractGalaxyCheckIDs preserves the narrower historical check parser. Unlike
// submissions it accepts a top-level JSON id or the first mods[].modId only;
// widening it to TOML/Quilt/all loader IDs would change filtering decisions.
func ExtractGalaxyCheckIDs(infos []InfoFile) []string {
	var ids []string
	for _, info := range infos {
		config := decodeMetadataJSON(info.Data)
		if id, ok := config["id"].(string); ok && id != "" {
			ids = append(ids, id)
		} else if mods, ok := config["mods"].([]any); ok && len(mods) > 0 {
			if mod, ok := mods[0].(map[string]any); ok {
				if id, ok := mod["modId"].(string); ok && id != "" {
					ids = append(ids, id)
				}
			}
		}
	}
	return ids
}

func decodeMetadataJSON(data string) map[string]any {
	var result map[string]any
	if json.Unmarshal([]byte(data), &result) != nil {
		return nil
	}
	return result
}

// ExtractModIDs reads actual loader mod IDs, never Modrinth project IDs or dependency IDs.
func ExtractModIDs(path string) []string {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil
	}
	defer r.Close()
	var infos []InfoFile
	for _, f := range r.File {
		name := filepath.Base(f.Name)
		switch name {
		case "fabric.mod.json", "quilt.mod.json", "mods.toml", "neoforge.mods.toml":
			if f.FileInfo().IsDir() {
				continue
			}
			data, err := readZipEntry(f)
			if err == nil {
				infos = append(infos, InfoFile{Name: name, Data: string(data)})
			}
		}
	}
	return ExtractModIDsFromInfos(infos)
}
