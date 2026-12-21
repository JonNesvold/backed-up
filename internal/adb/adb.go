// Package adb is the only place backed-up talks to the phone.
// Every call is logged; every failure is returned, never retried.
package adb

import (
	"fmt"
	"log/slog"

	"backed-up/internal/command"
	"backed-up/internal/core"
	"backed-up/internal/spec"
)

// Client runs adb against one device.
type Client struct {
	Bin    string
	Serial string
}

// Run executes adb with args and returns its stdout.
func (c Client) Run(args ...string) (string, error) {
	full := core.ADBArgs(core.ADBArgsParams{Serial: c.Serial, Args: args})
	slog.Info("adb call", "args", full)
	out, err := command.Run(command.RunParams{Bin: c.Bin, Args: full})
	if err != nil {
		slog.Error("adb call failed", "args", full, "err", err, "stderr", out.Stderr)
		return "", fmt.Errorf("adb %v: %w: %s", full, err, out.Stderr)
	}
	slog.Info("adb call done", "args", full, "stdout_bytes", len(out.Stdout))
	return out.Stdout, nil
}

// WaitForDevice blocks until the device is connected and authorized.
func (c Client) WaitForDevice() error {
	_, err := c.Run("wait-for-device")
	return err
}

// WaitForDisconnect blocks until the device is gone.
func (c Client) WaitForDisconnect() error {
	_, err := c.Run("wait-for-disconnect")
	return err
}

// ThirdPartyPackages returns the installed third-party package names.
func (c Client) ThirdPartyPackages() ([]string, error) {
	out, err := c.Run("shell", "pm", "list", "packages", "-3")
	if err != nil {
		return nil, err
	}
	return core.ParsePackageLines(out), nil
}

// DisabledPackages returns the disabled package names.
func (c Client) DisabledPackages() ([]string, error) {
	out, err := c.Run("shell", "pm", "list", "packages", "-d")
	if err != nil {
		return nil, err
	}
	return core.ParsePackageLines(out), nil
}

// APKPaths returns the on-device APK paths of a package (base and splits).
func (c Client) APKPaths(pkg string) ([]string, error) {
	out, err := c.Run("shell", "pm", "path", pkg)
	if err != nil {
		return nil, err
	}
	return core.ParsePackageLines(out), nil
}

// GrantedPermissions returns the runtime permissions granted to a package.
func (c Client) GrantedPermissions(pkg string) ([]string, error) {
	out, err := c.Run("shell", "dumpsys", "package", pkg)
	if err != nil {
		return nil, err
	}
	return core.ParseGrantedPermissions(out), nil
}

// Settings returns every setting in every namespace in core.Namespaces.
func (c Client) Settings() ([]spec.Setting, error) {
	settings := []spec.Setting{}
	for _, namespace := range core.Namespaces {
		out, err := c.Run("shell", "settings", "list", namespace)
		if err != nil {
			return nil, err
		}
		settings = append(settings, core.ParseSettings(core.ParseSettingsParams{Namespace: namespace, Output: out})...)
	}
	return settings, nil
}

// SettingsDump returns user 0 settings from `dumpsys settings`,
// with the package that last set each one.
func (c Client) SettingsDump() (core.DumpParseResult, error) {
	out, err := c.Run("shell", "dumpsys", "settings")
	if err != nil {
		return core.DumpParseResult{}, err
	}
	return core.ParseDumpsysSettings(out), nil
}

// PullParams holds the arguments for Pull.
type PullParams struct {
	Remote string
	Local  string
}

// Pull copies a file from the phone.
func (c Client) Pull(params PullParams) error {
	_, err := c.Run("pull", params.Remote, params.Local)
	return err
}

// InstallMultiple installs one package from its base and split APKs.
func (c Client) InstallMultiple(apks []string) error {
	_, err := c.Run(append([]string{"install-multiple"}, apks...)...)
	return err
}

// GrantParams holds the arguments for Grant.
type GrantParams struct {
	Package    string
	Permission string
}

// Grant grants a runtime permission to a package.
func (c Client) Grant(params GrantParams) error {
	_, err := c.Run("shell", "pm", "grant", params.Package, params.Permission)
	return err
}

// DisableUser disables a package for user 0.
func (c Client) DisableUser(pkg string) error {
	_, err := c.Run("shell", "pm", "disable-user", "--user", "0", pkg)
	return err
}

// PutSetting writes one setting. The value is quoted for the device shell.
func (c Client) PutSetting(setting spec.Setting) error {
	_, err := c.Run("shell", "settings", "put", setting.Namespace, setting.Key, core.ShellQuote(setting.Value))
	return err
}
