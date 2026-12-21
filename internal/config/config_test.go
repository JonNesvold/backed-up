package config

import (
	"reflect"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.ADB != "adb" {
		t.Errorf("ADB = %q, want %q", cfg.ADB, "adb")
	}
	if cfg.Serial != "" {
		t.Errorf("Serial = %q, want empty", cfg.Serial)
	}
	if cfg.Dir != "backup" {
		t.Errorf("Dir = %q, want %q", cfg.Dir, "backup")
	}
	if cfg.Notify != "notify-send" {
		t.Errorf("Notify = %q, want %q", cfg.Notify, "notify-send")
	}
	wantSkip := []string{"android_id", "bluetooth_address", "bluetooth_addr_valid", "bluetooth_name", "device_name", "boot_count", "adb_enabled", "development_settings_enabled", "time_to_full_millis", "flashlight_available", "flashlight_enabled", "is_wallet_service_available", "nfc.ndef_aid_registered"}
	if !reflect.DeepEqual(cfg.SkipKeys, wantSkip) {
		t.Errorf("SkipKeys = %v, want %v", cfg.SkipKeys, wantSkip)
	}
	wantSetters := []string{"com.android.settings", "com.android.systemui", "com.android.launcher3", "com.android.nfc"}
	if !reflect.DeepEqual(cfg.Setters, wantSetters) {
		t.Errorf("Setters = %v, want %v", cfg.Setters, wantSetters)
	}
}

func TestLoadEnvOverride(t *testing.T) {
	t.Setenv("BACKED_UP_ADB", "/opt/adb")
	t.Setenv("BACKED_UP_SERIAL", "ABC123")
	t.Setenv("BACKED_UP_DIR", "/tmp/phone")
	t.Setenv("BACKED_UP_SKIP_KEYS", "a,b")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.ADB != "/opt/adb" {
		t.Errorf("ADB = %q, want %q", cfg.ADB, "/opt/adb")
	}
	if cfg.Serial != "ABC123" {
		t.Errorf("Serial = %q, want %q", cfg.Serial, "ABC123")
	}
	if cfg.Dir != "/tmp/phone" {
		t.Errorf("Dir = %q, want %q", cfg.Dir, "/tmp/phone")
	}
	if !reflect.DeepEqual(cfg.SkipKeys, []string{"a", "b"}) {
		t.Errorf("SkipKeys = %v, want [a b]", cfg.SkipKeys)
	}
}
