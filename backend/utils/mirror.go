package utils

import "strings"

// MirrorUrls holds mirror URL configuration for different platforms.
type MirrorUrls struct {
	ModrinthURL    string
	CurseForgeURL  string
	ModrinthDurl   string
	CurseForgeDurl string
}

// GetMirrorUrls returns the mirror URLs based on the config's mcimirror setting.
func GetMirrorUrls(mcimMode string) MirrorUrls {
	switch mcimMode {
	case "on":
		// 全部使用 MCIM 镜像
		return MirrorUrls{
			ModrinthURL:    "https://mod.mcimirror.top/modrinth",
			CurseForgeURL:  "https://mod.mcimirror.top/curseforge",
			ModrinthDurl:   "https://mod.mcimirror.top",
			CurseForgeDurl: "https://mod.mcimirror.top",
		}
	case "partial":
		// 仅 Modrinth 下载使用 MCIM，API 使用官方
		return MirrorUrls{
			ModrinthURL:    "https://api.modrinth.com",
			CurseForgeURL:  "https://api.curseforge.com",
			ModrinthDurl:   "https://mod.mcimirror.top",
			CurseForgeDurl: "https://edge.forgecdn.net",
		}
	default:
		// 'off' 或未设置：全部使用官方源
		return MirrorUrls{
			ModrinthURL:    "https://api.modrinth.com",
			CurseForgeURL:  "https://api.curseforge.com",
			ModrinthDurl:   "https://cdn.modrinth.com",
			CurseForgeDurl: "https://edge.forgecdn.net",
		}
	}
}

// IsMCIMirrorURL checks if a URL points to the MCIM mirror.
func IsMCIMirrorURL(url string) bool {
	return strings.Contains(url, "mod.mcimirror.top")
}
