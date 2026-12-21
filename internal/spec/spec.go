// Package spec defines spec.json, the captured state of a phone, and reads and writes it.
package spec

import (
	"encoding/json"
	"log/slog"
	"os"
)

// Setting is one entry from `settings list <namespace>`.
type Setting struct {
	Namespace string `json:"namespace"`
	Key       string `json:"key"`
	Value     string `json:"value"`
}

// Package is one third-party app: its APK file names and granted runtime permissions.
type Package struct {
	Name        string   `json:"name"`
	APKs        []string `json:"apks"`
	Permissions []string `json:"permissions"`
}

// Spec is the full captured state of a phone.
type Spec struct {
	Packages []Package `json:"packages"`
	Disabled []string  `json:"disabled"`
	Settings []Setting `json:"settings"`
}

// WriteParams holds the arguments for Write.
type WriteParams struct {
	Path string
	Spec Spec
}

// Write stores the spec as indented JSON.
func Write(params WriteParams) error {
	slog.Info("spec write start", "path", params.Path)
	data, err := json.MarshalIndent(params.Spec, "", "\t")
	if err != nil {
		slog.Error("spec marshal failed", "path", params.Path, "err", err)
		return err
	}
	data = append(data, '\n')
	err = os.WriteFile(params.Path, data, 0o644)
	if err != nil {
		slog.Error("spec write failed", "path", params.Path, "err", err)
		return err
	}
	slog.Info("spec write done", "path", params.Path, "bytes", len(data))
	return nil
}

// Read loads a spec from JSON.
func Read(path string) (Spec, error) {
	slog.Info("spec read start", "path", path)
	data, err := os.ReadFile(path)
	if err != nil {
		slog.Error("spec read failed", "path", path, "err", err)
		return Spec{}, err
	}
	var result Spec
	err = json.Unmarshal(data, &result)
	if err != nil {
		slog.Error("spec unmarshal failed", "path", path, "err", err)
		return Spec{}, err
	}
	slog.Info("spec read done", "path", path, "packages", len(result.Packages), "disabled", len(result.Disabled), "settings", len(result.Settings))
	return result, nil
}
