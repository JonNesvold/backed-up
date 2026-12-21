package main

import (
	"log/slog"
	"os"
	"path/filepath"

	"backed-up/internal/adb"
	"backed-up/internal/core"
	"backed-up/internal/spec"
)

type captureParams struct {
	Client   adb.Client
	Dir      string
	SkipKeys []string
	Setters  []string
}

// capture reads the phone and writes spec.json plus every APK into Dir.
func capture(params captureParams) error {
	slog.Info("capture start", "dir", params.Dir)
	err := os.MkdirAll(params.Dir, 0o755)
	if err != nil {
		slog.Error("create backup dir failed", "dir", params.Dir, "err", err)
		return err
	}
	names, err := params.Client.ThirdPartyPackages()
	if err != nil {
		return err
	}
	slog.Info("packages found", "count", len(names))
	packages := make([]spec.Package, 0, len(names))
	for _, name := range names {
		pkg, err := capturePackage(capturePackageParams{Client: params.Client, Dir: params.Dir, Name: name})
		if err != nil {
			return err
		}
		packages = append(packages, pkg)
	}
	disabled, err := params.Client.DisabledPackages()
	if err != nil {
		return err
	}
	slog.Info("disabled packages found", "count", len(disabled))
	dump, err := params.Client.SettingsDump()
	if err != nil {
		return err
	}
	if dump.Skipped > 0 {
		slog.Warn("settings dump lines not parsed", "count", dump.Skipped)
	}
	kept := core.SelectSettings(core.SelectSettingsParams{Entries: dump.Entries, Setters: params.Setters, SkipKeys: params.SkipKeys})
	slog.Info("settings captured", "total", len(dump.Entries), "kept", len(kept), "setters", params.Setters)
	result := core.SortSpec(spec.Spec{Packages: packages, Disabled: disabled, Settings: kept})
	err = spec.Write(spec.WriteParams{Path: filepath.Join(params.Dir, core.SpecFile), Spec: result})
	if err != nil {
		return err
	}
	slog.Info("capture done", "dir", params.Dir, "packages", len(result.Packages), "disabled", len(result.Disabled), "settings", len(result.Settings))
	return nil
}

type capturePackageParams struct {
	Client adb.Client
	Dir    string
	Name   string
}

// capturePackage pulls one package's APKs and reads its granted runtime permissions.
func capturePackage(params capturePackageParams) (spec.Package, error) {
	slog.Info("capture package start", "package", params.Name)
	remotes, err := params.Client.APKPaths(params.Name)
	if err != nil {
		return spec.Package{}, err
	}
	localDir := filepath.Join(params.Dir, core.APKDir, params.Name)
	err = os.MkdirAll(localDir, 0o755)
	if err != nil {
		slog.Error("create apk dir failed", "dir", localDir, "err", err)
		return spec.Package{}, err
	}
	apks := make([]string, 0, len(remotes))
	for _, remote := range remotes {
		name := core.APKName(remote)
		err = params.Client.Pull(adb.PullParams{Remote: remote, Local: filepath.Join(localDir, name)})
		if err != nil {
			return spec.Package{}, err
		}
		apks = append(apks, name)
	}
	permissions, err := params.Client.GrantedPermissions(params.Name)
	if err != nil {
		return spec.Package{}, err
	}
	slog.Info("capture package done", "package", params.Name, "apks", len(apks), "permissions", len(permissions))
	return spec.Package{Name: params.Name, APKs: apks, Permissions: permissions}, nil
}
