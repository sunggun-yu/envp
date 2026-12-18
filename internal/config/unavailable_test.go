package config

import (
	"errors"
	"testing"
)

func TestUnavailableConfigFile(t *testing.T) {
	want := errors.New("config file /x/taem.yaml does not exist")
	cf := UnavailableConfigFile("/x/taem.yaml", want)

	if cf.Name() != "/x/taem.yaml" {
		t.Errorf("Name() = %q", cf.Name())
	}
	if !errors.Is(cf.Err(), want) {
		t.Errorf("Err() = %v, want %v", cf.Err(), want)
	}
	if _, err := cf.Read(); !errors.Is(err, want) {
		t.Errorf("Read() error = %v, want %v", err, want)
	}
	if err := cf.Save(); !errors.Is(err, want) {
		t.Errorf("Save() error = %v, want %v", err, want)
	}
	if err := cf.CheckRewritable(); !errors.Is(err, want) {
		t.Errorf("CheckRewritable() error = %v, want %v", err, want)
	}

	ok, err := NewConfigFile(t.TempDir() + "/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if ok.Err() != nil {
		t.Errorf("Err() of a usable file = %v, want nil", ok.Err())
	}
}
