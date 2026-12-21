package core

import (
	"path/filepath"
	"reflect"
	"testing"

	"backed-up/internal/spec"
)

func TestADBArgs(t *testing.T) {
	cases := []struct {
		name   string
		params ADBArgsParams
		want   []string
	}{
		{name: "no serial", params: ADBArgsParams{Serial: "", Args: []string{"shell", "ls"}}, want: []string{"shell", "ls"}},
		{name: "serial", params: ADBArgsParams{Serial: "X1", Args: []string{"shell", "ls"}}, want: []string{"-s", "X1", "shell", "ls"}},
	}
	for _, c := range cases {
		got := ADBArgs(c.params)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestADBArgsDoesNotMutateInput(t *testing.T) {
	args := []string{"shell", "ls"}
	ADBArgs(ADBArgsParams{Serial: "X1", Args: args})
	if !reflect.DeepEqual(args, []string{"shell", "ls"}) {
		t.Errorf("input mutated: %v", args)
	}
}

func TestParsePackageLines(t *testing.T) {
	output := "package:b.app\r\npackage:a.app\n\npackage:a.app\nnoise\n"
	got := ParsePackageLines(output)
	want := []string{"a.app", "b.app"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParsePackageLinesPaths(t *testing.T) {
	output := "package:/data/app/~~x==/com.a-y==/base.apk\npackage:/data/app/~~x==/com.a-y==/split_config.en.apk\n"
	got := ParsePackageLines(output)
	want := []string{"/data/app/~~x==/com.a-y==/base.apk", "/data/app/~~x==/com.a-y==/split_config.en.apk"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAPKName(t *testing.T) {
	got := APKName("/data/app/~~x==/com.a-y==/base.apk")
	if got != "base.apk" {
		t.Errorf("got %q, want %q", got, "base.apk")
	}
}

func TestLocalAPKPaths(t *testing.T) {
	pkg := spec.Package{Name: "com.a", APKs: []string{"base.apk", "split.apk"}}
	got := LocalAPKPaths(LocalAPKPathsParams{Dir: "backup", Package: pkg})
	want := []string{
		filepath.Join("backup", "apks", "com.a", "base.apk"),
		filepath.Join("backup", "apks", "com.a", "split.apk"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParseSettings(t *testing.T) {
	output := "a=1\r\nb=\nc=x=y\nnoequals\n"
	got := ParseSettings(ParseSettingsParams{Namespace: "secure", Output: output})
	want := []spec.Setting{
		{Namespace: "secure", Key: "a", Value: "1"},
		{Namespace: "secure", Key: "b", Value: ""},
		{Namespace: "secure", Key: "c", Value: "x=y"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParseGrantedPermissions(t *testing.T) {
	output := `    install permissions:
      android.permission.INTERNET: granted=true
    User 0: ceDataInode=1 installed=true
      runtime permissions:
        android.permission.CAMERA: granted=true, flags=[ USER_SET ]
        android.permission.RECORD_AUDIO: granted=false, flags=[ USER_SET ]
        android.permission.POST_NOTIFICATIONS: granted=true, flags=[ USER_SET ]
      enabledComponents:
        android.permission.LATE: granted=true
`
	got := ParseGrantedPermissions(output)
	want := []string{"android.permission.CAMERA", "android.permission.POST_NOTIFICATIONS"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParseGrantedPermissionsNone(t *testing.T) {
	got := ParseGrantedPermissions("    install permissions:\n      android.permission.INTERNET: granted=true\n")
	if len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

func TestParseDumpsysSettings(t *testing.T) {
	output := `CONFIG SETTINGS (user 0)
  _id:1 name:flag pkg:android value:x default:x defaultSystemSet:true

GLOBAL SETTINGS (user 0)
  _id:140 name:private_dns_specifier pkg:com.android.settings value:dns.mullvad.net default:dns.mullvad.net defaultSystemSet:true notPreservedInRestore
  _id:141 name:device_name pkg:android value:Pixel 9a default:Pixel 9a defaultSystemSet:true
  _id:142 name:broken line
SECURE SETTINGS (user 0)
  _id:831 name:location_mode pkg:android value:3 default:3 defaultSystemSet:true
  _id:832 name:no_default pkg:com.android.systemui value:a b c
  _id:833 name:clock_seconds pkg:com.android.systemui value:{null} default:{null} defaultSystemSet:true
SYSTEM SETTINGS (user 0)
  _id:5 name:screen_brightness pkg:com.android.systemui value:120 default:102 defaultSystemSet:true
SECURE SETTINGS (user 10)
  _id:9 name:other_user pkg:com.android.settings value:1 default:0
`
	got := ParseDumpsysSettings(output)
	want := DumpParseResult{
		Entries: []DumpEntry{
			{Namespace: "global", Key: "private_dns_specifier", Value: "dns.mullvad.net", Setter: "com.android.settings"},
			{Namespace: "global", Key: "device_name", Value: "Pixel 9a", Setter: "android"},
			{Namespace: "secure", Key: "location_mode", Value: "3", Setter: "android"},
			{Namespace: "secure", Key: "no_default", Value: "a b c", Setter: "com.android.systemui"},
			{Namespace: "secure", Key: "clock_seconds", Value: "null", Setter: "com.android.systemui"},
			{Namespace: "system", Key: "screen_brightness", Value: "120", Setter: "com.android.systemui"},
		},
		Skipped: 1,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestSelectSettings(t *testing.T) {
	entries := []DumpEntry{
		{Namespace: "global", Key: "private_dns_specifier", Value: "dns.mullvad.net", Setter: "com.android.settings"},
		{Namespace: "secure", Key: "location_mode", Value: "3", Setter: "android"},
		{Namespace: "global", Key: "adb_enabled", Value: "1", Setter: "com.android.settings"},
		{Namespace: "secure", Key: "unset", Value: "null", Setter: "com.android.systemui"},
		{Namespace: "system", Key: "screen_brightness", Value: "120", Setter: "com.android.systemui"},
	}
	got := SelectSettings(SelectSettingsParams{
		Entries:  entries,
		Setters:  []string{"com.android.settings", "com.android.systemui"},
		SkipKeys: []string{"adb_enabled"},
	})
	want := []spec.Setting{
		{Namespace: "global", Key: "private_dns_specifier", Value: "dns.mullvad.net"},
		{Namespace: "system", Key: "screen_brightness", Value: "120"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFilterSettings(t *testing.T) {
	settings := []spec.Setting{
		{Namespace: "global", Key: "device_name", Value: "Pixel"},
		{Namespace: "secure", Key: "unset", Value: "null"},
		{Namespace: "system", Key: "keep", Value: "1"},
	}
	got := FilterSettings(FilterSettingsParams{Settings: settings, SkipKeys: []string{"device_name"}})
	want := []spec.Setting{{Namespace: "system", Key: "keep", Value: "1"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDiffSettings(t *testing.T) {
	want := []spec.Setting{
		{Namespace: "secure", Key: "a", Value: "1"},
		{Namespace: "secure", Key: "b", Value: "2"},
		{Namespace: "global", Key: "c", Value: "3"},
		{Namespace: "global", Key: "a", Value: "1"},
	}
	have := []spec.Setting{
		{Namespace: "secure", Key: "a", Value: "1"},
		{Namespace: "secure", Key: "b", Value: "9"},
		{Namespace: "global", Key: "a", Value: "0"},
	}
	got := DiffSettings(DiffSettingsParams{Want: want, Have: have})
	expected := []spec.Setting{
		{Namespace: "secure", Key: "b", Value: "2"},
		{Namespace: "global", Key: "c", Value: "3"},
		{Namespace: "global", Key: "a", Value: "1"},
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("got %v, want %v", got, expected)
	}
}

func TestMissingPackages(t *testing.T) {
	want := []spec.Package{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	got := MissingPackages(MissingPackagesParams{Want: want, Have: []string{"b"}})
	expected := []spec.Package{{Name: "a"}, {Name: "c"}}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("got %v, want %v", got, expected)
	}
}

func TestNotifyAskArgs(t *testing.T) {
	got := NotifyAskArgs(NotifyAskArgsParams{Title: "backed-up", Body: "Phone connected", Action: "Run backup"})
	want := []string{"--app-name=backed-up", "--urgency=critical", "--action=default=Run backup", "--wait", "backed-up", "Phone connected"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNotifyChoseDefault(t *testing.T) {
	cases := map[string]bool{
		"default\n": true,
		"default":   true,
		"":          false,
		"\n":        false,
		"other\n":   false,
	}
	for input, want := range cases {
		got := NotifyChoseDefault(input)
		if got != want {
			t.Errorf("NotifyChoseDefault(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestNotifyTellArgs(t *testing.T) {
	got := NotifyTellArgs(NotifyTellArgsParams{Title: "backed-up", Body: "Backup done.", Urgency: "normal"})
	want := []string{"--app-name=backed-up", "--urgency=normal", "backed-up", "Backup done."}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestShellQuote(t *testing.T) {
	cases := map[string]string{
		"":      "''",
		"plain": "'plain'",
		"a b":   "'a b'",
		"it's":  `'it'\''s'`,
	}
	for input, want := range cases {
		got := ShellQuote(input)
		if got != want {
			t.Errorf("ShellQuote(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestSortSpec(t *testing.T) {
	input := spec.Spec{
		Packages: []spec.Package{{Name: "b"}, {Name: "a"}},
		Disabled: []string{"z", "y", "z"},
		Settings: []spec.Setting{
			{Namespace: "system", Key: "b"},
			{Namespace: "global", Key: "z"},
			{Namespace: "system", Key: "a"},
		},
	}
	got := SortSpec(input)
	want := spec.Spec{
		Packages: []spec.Package{{Name: "a"}, {Name: "b"}},
		Disabled: []string{"y", "z"},
		Settings: []spec.Setting{
			{Namespace: "global", Key: "z"},
			{Namespace: "system", Key: "a"},
			{Namespace: "system", Key: "b"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if input.Packages[0].Name != "b" || input.Settings[0].Key != "b" || input.Disabled[0] != "z" {
		t.Errorf("input mutated: %+v", input)
	}
}
