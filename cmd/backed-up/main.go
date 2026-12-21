// Command backed-up captures a GrapheneOS phone's apps, permissions and settings
// into spec.json, and applies that spec to a fresh install.
//
// Usage: backed-up capture|apply|watch
package main

import (
	"fmt"
	"log/slog"
	"os"

	"backed-up/internal/adb"
	"backed-up/internal/config"
	"backed-up/internal/notify"
)

const usage = "usage: backed-up capture|apply|watch"

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	command := os.Args[1]
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "err", err)
		os.Exit(1)
	}
	slog.Info("config loaded", "adb", cfg.ADB, "serial", cfg.Serial, "dir", cfg.Dir, "skip_keys", cfg.SkipKeys, "setters", cfg.Setters)
	slog.Info("notify config loaded", "notify", cfg.Notify)
	client := adb.Client{Bin: cfg.ADB, Serial: cfg.Serial}
	captureArgs := captureParams{Client: client, Dir: cfg.Dir, SkipKeys: cfg.SkipKeys, Setters: cfg.Setters}
	switch command {
	case "capture":
		err = capture(captureArgs)
	case "watch":
		err = watch(watchParams{Client: client, Notify: notify.Client{Bin: cfg.Notify}, Capture: captureArgs})
	case "apply":
		err = apply(applyParams{Client: client, Dir: cfg.Dir, SkipKeys: cfg.SkipKeys})
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		slog.Error("command failed", "command", command, "err", err)
		os.Exit(1)
	}
	slog.Info("command done", "command", command)
}
