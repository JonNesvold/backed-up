package main

import (
	"log/slog"
	"path/filepath"

	"backed-up/internal/adb"
	"backed-up/internal/core"
	"backed-up/internal/spec"
)

type applyParams struct {
	Client   adb.Client
	Dir      string
	SkipKeys []string
}

// apply makes the phone match spec.json in Dir: installs missing packages,
// grants permissions, disables packages and writes changed settings.
// It stops at the first failure.
func apply(params applyParams) error {
	slog.Info("apply start", "dir", params.Dir)
	want, err := spec.Read(filepath.Join(params.Dir, core.SpecFile))
	if err != nil {
		return err
	}
	installed, err := params.Client.ThirdPartyPackages()
	if err != nil {
		return err
	}
	missing := core.MissingPackages(core.MissingPackagesParams{Want: want.Packages, Have: installed})
	slog.Info("packages to install", "count", len(missing))
	for _, pkg := range missing {
		slog.Info("install package start", "package", pkg.Name)
		err = params.Client.InstallMultiple(core.LocalAPKPaths(core.LocalAPKPathsParams{Dir: params.Dir, Package: pkg}))
		if err != nil {
			return err
		}
		slog.Info("install package done", "package", pkg.Name)
	}
	for _, pkg := range want.Packages {
		for _, permission := range pkg.Permissions {
			err = params.Client.Grant(adb.GrantParams{Package: pkg.Name, Permission: permission})
			if err != nil {
				return err
			}
		}
	}
	slog.Info("permissions granted")
	for _, name := range want.Disabled {
		err = params.Client.DisableUser(name)
		if err != nil {
			return err
		}
	}
	slog.Info("packages disabled", "count", len(want.Disabled))
	current, err := params.Client.Settings()
	if err != nil {
		return err
	}
	desired := core.FilterSettings(core.FilterSettingsParams{Settings: want.Settings, SkipKeys: params.SkipKeys})
	changes := core.DiffSettings(core.DiffSettingsParams{Want: desired, Have: current})
	slog.Info("settings to change", "count", len(changes))
	for _, setting := range changes {
		err = params.Client.PutSetting(setting)
		if err != nil {
			return err
		}
	}
	slog.Info("apply done", "installed", len(missing), "disabled", len(want.Disabled), "settings_changed", len(changes))
	return nil
}
