// Package core holds every shared function. All of them are pure:
// data in, data out, no adb, no files, no globals that change.
package core

import (
	"path"
	"path/filepath"
	"sort"
	"strings"

	"backed-up/internal/spec"
)

// SpecFile is the name of the captured spec inside the backup directory.
const SpecFile = "spec.json"

// APKDir is the directory inside the backup directory holding pulled APKs.
const APKDir = "apks"

// Namespaces are the settings namespaces captured and applied, in order.
var Namespaces = []string{"system", "secure", "global"}

// ADBArgsParams holds the arguments for ADBArgs.
type ADBArgsParams struct {
	Serial string
	Args   []string
}

// ADBArgs prefixes args with "-s <serial>" when a serial is set.
func ADBArgs(params ADBArgsParams) []string {
	if params.Serial == "" {
		return append([]string{}, params.Args...)
	}
	return append([]string{"-s", params.Serial}, params.Args...)
}

// ParsePackageLines reads `pm list packages` or `pm path` output
// and returns the values after "package:", sorted and deduplicated.
func ParsePackageLines(output string) []string {
	values := []string{}
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "package:") {
			continue
		}
		values = append(values, strings.TrimPrefix(trimmed, "package:"))
	}
	return sortedUnique(values)
}

// APKName returns the file name of a remote APK path.
func APKName(remote string) string {
	return path.Base(remote)
}

// LocalAPKPathsParams holds the arguments for LocalAPKPaths.
type LocalAPKPathsParams struct {
	Dir     string
	Package spec.Package
}

// LocalAPKPaths returns where a package's APKs live inside the backup directory.
func LocalAPKPaths(params LocalAPKPathsParams) []string {
	paths := make([]string, 0, len(params.Package.APKs))
	for _, name := range params.Package.APKs {
		paths = append(paths, filepath.Join(params.Dir, APKDir, params.Package.Name, name))
	}
	return paths
}

// ParseSettingsParams holds the arguments for ParseSettings.
type ParseSettingsParams struct {
	Namespace string
	Output    string
}

// ParseSettings reads `settings list <namespace>` output.
// Lines without "=" are ignored.
func ParseSettings(params ParseSettingsParams) []spec.Setting {
	settings := []spec.Setting{}
	for _, line := range strings.Split(params.Output, "\n") {
		trimmed := strings.TrimRight(line, "\r")
		idx := strings.Index(trimmed, "=")
		if idx < 0 {
			continue
		}
		settings = append(settings, spec.Setting{
			Namespace: params.Namespace,
			Key:       trimmed[:idx],
			Value:     trimmed[idx+1:],
		})
	}
	return settings
}

// ParseGrantedPermissions reads `dumpsys package <pkg>` output and returns
// the runtime permissions marked granted=true, sorted and deduplicated.
// Install-time permissions are ignored.
func ParseGrantedPermissions(output string) []string {
	granted := []string{}
	inRuntime := false
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "runtime permissions:" {
			inRuntime = true
			continue
		}
		if !inRuntime {
			continue
		}
		idx := strings.Index(trimmed, ": granted=")
		if idx < 0 {
			inRuntime = false
			continue
		}
		if strings.HasPrefix(trimmed[idx:], ": granted=true") {
			granted = append(granted, trimmed[:idx])
		}
	}
	return sortedUnique(granted)
}

// DumpEntry is one user 0 setting from `dumpsys settings`, with the package that last set it.
type DumpEntry struct {
	Namespace string
	Key       string
	Value     string
	Setter    string
}

// DumpParseResult holds the parsed entries and the number of setting lines that could not be parsed.
type DumpParseResult struct {
	Entries []DumpEntry
	Skipped int
}

// dumpSections maps `dumpsys settings` section headers to namespaces.
// Any other header (CONFIG, other users) ends the current section.
var dumpSections = map[string]string{
	"GLOBAL SETTINGS (user 0)": "global",
	"SECURE SETTINGS (user 0)": "secure",
	"SYSTEM SETTINGS (user 0)": "system",
}

// ParseDumpsysSettings reads `dumpsys settings` output and returns the user 0
// global, secure and system settings with the package that last set each one.
func ParseDumpsysSettings(output string) DumpParseResult {
	result := DumpParseResult{Entries: []DumpEntry{}}
	namespace := ""
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, " SETTINGS (user ") {
			namespace = dumpSections[trimmed]
			continue
		}
		if namespace == "" || !strings.HasPrefix(trimmed, "_id:") {
			continue
		}
		entry, ok := parseDumpLine(trimmed)
		if !ok {
			result.Skipped++
			continue
		}
		entry.Namespace = namespace
		result.Entries = append(result.Entries, entry)
	}
	return result
}

// parseDumpLine reads one line like
// "_id:140 name:private_dns_specifier pkg:com.android.settings value:dns.mullvad.net default:dns.mullvad.net defaultSystemSet:true".
// The value ends at the first " default:", " defaultSystemSet:" or " notPreservedInRestore", or at the end of the line.
func parseDumpLine(line string) (DumpEntry, bool) {
	nameIdx := strings.Index(line, " name:")
	pkgIdx := strings.Index(line, " pkg:")
	valueIdx := strings.Index(line, " value:")
	if nameIdx < 0 || pkgIdx < nameIdx || valueIdx < pkgIdx {
		return DumpEntry{}, false
	}
	rest := line[valueIdx+len(" value:"):]
	end := len(rest)
	for _, marker := range []string{" default:", " defaultSystemSet:", " notPreservedInRestore"} {
		idx := strings.Index(rest, marker)
		if idx >= 0 && idx < end {
			end = idx
		}
	}
	value := rest[:end]
	// dumpsys prints an unset value as "{null}"; `settings list` prints "null".
	// Normalise so FilterSettings drops both.
	if value == "{null}" {
		value = "null"
	}
	return DumpEntry{
		Key:    line[nameIdx+len(" name:") : pkgIdx],
		Setter: line[pkgIdx+len(" pkg:") : valueIdx],
		Value:  value,
	}, true
}

// SelectSettingsParams holds the arguments for SelectSettings.
type SelectSettingsParams struct {
	Entries  []DumpEntry
	Setters  []string
	SkipKeys []string
}

// SelectSettings keeps the settings last set by one of Setters (user-facing apps
// such as Settings and System UI), then applies FilterSettings.
func SelectSettings(params SelectSettingsParams) []spec.Setting {
	setters := map[string]bool{}
	for _, setter := range params.Setters {
		setters[setter] = true
	}
	selected := []spec.Setting{}
	for _, entry := range params.Entries {
		if !setters[entry.Setter] {
			continue
		}
		selected = append(selected, spec.Setting{Namespace: entry.Namespace, Key: entry.Key, Value: entry.Value})
	}
	return FilterSettings(FilterSettingsParams{Settings: selected, SkipKeys: params.SkipKeys})
}

// FilterSettingsParams holds the arguments for FilterSettings.
type FilterSettingsParams struct {
	Settings []spec.Setting
	SkipKeys []string
}

// FilterSettings drops settings whose key is in SkipKeys and settings
// whose value is "null" (unset on the device; putting it would store the text "null").
func FilterSettings(params FilterSettingsParams) []spec.Setting {
	skip := map[string]bool{}
	for _, key := range params.SkipKeys {
		skip[key] = true
	}
	kept := []spec.Setting{}
	for _, setting := range params.Settings {
		if skip[setting.Key] || setting.Value == "null" {
			continue
		}
		kept = append(kept, setting)
	}
	return kept
}

// DiffSettingsParams holds the arguments for DiffSettings.
type DiffSettingsParams struct {
	Want []spec.Setting
	Have []spec.Setting
}

// DiffSettings returns the settings in Want that are missing from Have
// or have a different value, in Want's order.
func DiffSettings(params DiffSettingsParams) []spec.Setting {
	have := map[string]string{}
	for _, setting := range params.Have {
		have[settingID(setting)] = setting.Value
	}
	changes := []spec.Setting{}
	for _, setting := range params.Want {
		value, found := have[settingID(setting)]
		if found && value == setting.Value {
			continue
		}
		changes = append(changes, setting)
	}
	return changes
}

// MissingPackagesParams holds the arguments for MissingPackages.
type MissingPackagesParams struct {
	Want []spec.Package
	Have []string
}

// MissingPackages returns the packages in Want not installed according to Have.
func MissingPackages(params MissingPackagesParams) []spec.Package {
	installed := map[string]bool{}
	for _, name := range params.Have {
		installed[name] = true
	}
	missing := []spec.Package{}
	for _, pkg := range params.Want {
		if installed[pkg.Name] {
			continue
		}
		missing = append(missing, pkg)
	}
	return missing
}

// NotifyAskArgsParams holds the arguments for NotifyAskArgs.
type NotifyAskArgsParams struct {
	Title  string
	Body   string
	Action string
}

// NotifyAskArgs builds notify-send arguments for a notification whose default
// action (a click on the notification) is labelled Action, and that waits for the answer.
func NotifyAskArgs(params NotifyAskArgsParams) []string {
	return []string{"--app-name=backed-up", "--urgency=critical", "--action=default=" + params.Action, "--wait", params.Title, params.Body}
}

// NotifyChoseDefault reports whether notify-send --wait printed the default action.
func NotifyChoseDefault(output string) bool {
	return strings.TrimSpace(output) == "default"
}

// NotifyTellArgsParams holds the arguments for NotifyTellArgs.
type NotifyTellArgsParams struct {
	Title   string
	Body    string
	Urgency string
}

// NotifyTellArgs builds notify-send arguments for a plain notification.
func NotifyTellArgs(params NotifyTellArgsParams) []string {
	return []string{"--app-name=backed-up", "--urgency=" + params.Urgency, params.Title, params.Body}
}

// ShellQuote wraps s in single quotes for the device shell that `adb shell` uses.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// SortSpec returns a copy of s with packages, disabled packages and settings
// in a stable order, so the same phone always produces the same spec.json.
func SortSpec(s spec.Spec) spec.Spec {
	packages := append([]spec.Package{}, s.Packages...)
	sort.Slice(packages, func(i int, j int) bool {
		return packages[i].Name < packages[j].Name
	})
	settings := append([]spec.Setting{}, s.Settings...)
	sort.Slice(settings, func(i int, j int) bool {
		if settings[i].Namespace != settings[j].Namespace {
			return settings[i].Namespace < settings[j].Namespace
		}
		return settings[i].Key < settings[j].Key
	})
	return spec.Spec{
		Packages: packages,
		Disabled: sortedUnique(s.Disabled),
		Settings: settings,
	}
}

func settingID(setting spec.Setting) string {
	return setting.Namespace + "/" + setting.Key
}

func sortedUnique(values []string) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, value := range values {
		if seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
