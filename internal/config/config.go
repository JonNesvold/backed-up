// Package config loads backed-up settings from environment variables.
// Defaults live in the struct tags; environment variables override them.
package config

import (
	"github.com/ilyakaznacheev/cleanenv"
)

// Config holds every setting backed-up reads at startup.
type Config struct {
	ADB      string   `env:"BACKED_UP_ADB" env-default:"adb" env-description:"path to the adb binary"`
	Serial   string   `env:"BACKED_UP_SERIAL" env-default:"" env-description:"device serial passed to adb -s; empty lets adb pick the single connected device"`
	Dir      string   `env:"BACKED_UP_DIR" env-default:"backup" env-description:"directory holding spec.json and pulled APKs"`
	SkipKeys []string `env:"BACKED_UP_SKIP_KEYS" env-separator:"," env-default:"android_id,bluetooth_address,bluetooth_addr_valid,bluetooth_name,device_name,boot_count,adb_enabled,development_settings_enabled,time_to_full_millis,flashlight_available,flashlight_enabled,is_wallet_service_available,nfc.ndef_aid_registered" env-description:"device-bound or security-sensitive settings keys never captured or applied"`
	Notify   string   `env:"BACKED_UP_NOTIFY" env-default:"notify-send" env-description:"path to notify-send, used by watch"`
	Setters  []string `env:"BACKED_UP_SETTERS" env-separator:"," env-default:"com.android.settings,com.android.systemui,com.android.launcher3,com.android.nfc" env-description:"capture only settings last set by these packages"`
}

// Load reads the configuration from environment variables and tag defaults.
func Load() (Config, error) {
	var cfg Config
	err := cleanenv.ReadEnv(&cfg)
	return cfg, err
}
