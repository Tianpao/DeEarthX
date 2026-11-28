package strategies

import (
	"dex/backend/dearth/types"
	"encoding/json"
	"sort"
	"strings"
)

// MixinClassInspection is read-only evidence, not a whole-mod side verdict.
type MixinClassInspection struct {
	Config                string   `json:"config"`
	ClassName             string   `json:"className"`
	Side                  string   `json:"side"`
	Environment           string   `json:"environment"`
	Registered            bool     `json:"registered"`
	Targets               []string `json:"targets"`
	ClientReferences      []string `json:"clientReferences"`
	RemapDisabled         bool     `json:"remapDisabled"`
	HasRefmap             bool     `json:"hasRefmap"`
	Status                string   `json:"status"`
	Reason                string   `json:"reason"`
	ClientEvidence        bool     `json:"clientEvidence"`
	DynamicPlugin         bool     `json:"dynamicPlugin"`
	Optional              bool     `json:"optional"`
	Pseudo                bool     `json:"pseudo"`
	EnvironmentAnnotation bool     `json:"environmentAnnotation"`
	ScanIncomplete        bool     `json:"scanIncomplete"`
	Parsed                bool     `json:"parsed"`
	UnmappedTargets       bool     `json:"unmappedTargets"`
}

type MixinCoverage struct {
	Config        string   `json:"config"`
	Declared      int      `json:"declared"`
	Read          int      `json:"read"`
	Parsed        int      `json:"parsed"`
	Incomplete    bool     `json:"incomplete"`
	UnreadClasses []string `json:"unreadClasses"`
	Warnings      []string `json:"warnings"`
}

func InspectMixinCoverage(mixins []types.MixinFile, details []MixinClassInspection) []MixinCoverage {
	out := make([]MixinCoverage, 0, len(mixins))
	for _, m := range mixins {
		c := MixinCoverage{Config: m.Name, Declared: m.DeclaredClasses, Read: len(m.Classes), Incomplete: m.Incomplete, UnreadClasses: m.UnreadClasses, Warnings: append([]string{}, m.Warnings...)}
		if c.Declared == 0 {
			c.Declared = len(m.Classes)
		}
		for _, d := range details {
			if d.Config == m.Name && d.Parsed {
				c.Parsed++
			}
		}
		if c.Parsed < c.Read {
			c.Incomplete = true
			c.Warnings = append(c.Warnings, "部分 class 解析失败或超过 JAR 解析预算")
		}
		out = append(out, c)
	}
	return out
}

func InspectMixinClasses(mixins []types.MixinFile) []MixinClassInspection {
	results := make([]MixinClassInspection, 0)
	budget := maxMixinClassesPerJar
	for _, m := range mixins {
		base := MixinClassInspection{Config: m.Name, Environment: m.Environment, Registered: m.Registered, HasRefmap: len(m.Refmap) > 0, Targets: []string{}, ClientReferences: []string{}, Status: "unknown"}
		var cfg mixinConfigWanted
		valid := json.Unmarshal([]byte(m.Data), &cfg) == nil
		base.DynamicPlugin = cfg.Plugin != ""
		base.Optional = cfg.Required != nil && !*cfg.Required
		base.ScanIncomplete = m.Incomplete || !valid
		refmapClients := refmapClientSet(m.Refmap)
		if len(m.Classes) == 0 {
			base.Reason = "没有可解析的 Mixin class，配置可能为空、缺失或提取不完整"
			results = append(results, base)
			continue
		}
		for _, cls := range m.Classes {
			d := base
			d.ClassName = strings.ReplaceAll(trimClassSuffix(cls.Name), "/", ".")
			d.Side = cls.Side
			if budget <= 0 {
				d.Reason = "达到扫描上限，未解析此 class"
				results = append(results, d)
				continue
			}
			budget--
			info := parseMixinClass(cls.Bytes)
			if info == nil {
				d.Reason = "class 损坏、格式不支持或解析不完整"
				results = append(results, d)
				continue
			}
			d.RemapDisabled = info.remapDisabled
			d.Parsed = true
			d.Pseudo = info.pseudo
			d.EnvironmentAnnotation = info.classEnvClient || info.memberEnvClient
			d.Targets = displayClassNames(info.targets)
			d.ClientReferences = displayClassNames(info.clientReferences)
			evidence := info.referencesClient || refmapClients[trimClassSuffix(cls.Name)]
			for _, target := range info.targets {
				if isClientOwner(target) {
					evidence = true
				}
				if strings.HasPrefix(target, "net/minecraft/class_") {
					d.UnmappedTargets = true
				}
			}
			d.ClientEvidence = evidence
			switch {
			case !valid:
				d.Reason = "配置无法解析，不能确定生效环境"
			case !m.Registered:
				d.Reason = "仅发现资源，尚未确认由加载器注册"
			case m.Environment == "client" || cls.Side == "client":
				d.Status = "isolated"
				d.Reason = "由客户端注册环境或 client 数组隔离，不代表整个模组仅客户端可用"
			case cfg.Plugin != "":
				d.Reason = "存在动态 Mixin 插件，是否应用由运行时决定"
			case cfg.Required != nil && !*cfg.Required:
				d.Reason = "可选配置，不能据此认定服务端加载失败"
			case info.pseudo:
				d.Reason = "带 @Pseudo，目标缺失可能被容忍"
			case info.classEnvClient || info.memberEnvClient:
				d.Reason = "存在客户端环境注解，需要结合加载器运行时行为判断"
			case cls.Side != "common" && cls.Side != "server":
				d.Reason = "无法确定 class 的生效分组"
			case evidence:
				d.Status = "risk"
				d.Reason = "非客户端隔离的 Mixin 存在客户端目标或引用；只是静态风险，不自动移动模组"
			case len(info.targets) == 0:
				d.Reason = "没有读到 @Mixin 目标，不能确认目标环境"
			case d.UnmappedTargets:
				d.Reason = "目标使用 intermediary 类名，未加载对应版本映射，不能判断目标环境"
			default:
				d.Status = "no_evidence"
				d.Reason = "未发现已知客户端证据；不等于确认服务端安全，混淆名称也不猜测"
			}
			results = append(results, d)
		}
	}
	return results
}

func displayClassNames(names []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(names))
	for _, name := range names {
		name = strings.ReplaceAll(name, "/", ".")
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}
