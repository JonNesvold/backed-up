package spec

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestWriteReadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spec.json")
	want := Spec{
		Packages: []Package{
			{Name: "app.a", APKs: []string{"base.apk", "split_config.arm64_v8a.apk"}, Permissions: []string{"android.permission.CAMERA"}},
		},
		Disabled: []string{"com.android.example"},
		Settings: []Setting{
			{Namespace: "secure", Key: "location_mode", Value: "0"},
			{Namespace: "global", Key: "empty", Value: ""},
		},
	}
	err := Write(WriteParams{Path: path, Spec: want})
	if err != nil {
		t.Fatalf("Write() error: %v", err)
	}
	got, err := Read(path)
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip mismatch:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestReadMissingFile(t *testing.T) {
	_, err := Read(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil {
		t.Fatal("Read() on missing file returned nil error")
	}
}
