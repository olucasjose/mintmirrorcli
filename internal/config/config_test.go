package config

import (
	"strings"
	"testing"
)

func TestGetOSCodename(t *testing.T) {
	mockOSRelease := `NAME="Linux Mint"
VERSION="22 (Wilma)"
ID=linuxmint
ID_LIKE="ubuntu debian"
PRETTY_NAME="Linux Mint 22"
VERSION_ID="22"
VERSION_CODENAME=wilma
UBUNTU_CODENAME=noble`

	codename, err := GetOSCodename(strings.NewReader(mockOSRelease))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if codename != "wilma" {
		t.Errorf("esperava 'wilma', obteve '%s'", codename)
	}
}

func TestParseMintConfig(t *testing.T) {
	mockMintConf := `[general]
description=Linux Mint 22 "Wilma"
codename=wilma
base_codename=noble
use_ppas=true

[mirrors]
default=http://packages.linuxmint.com
base_default=http://archive.ubuntu.com/ubuntu
mirrors=/dev/null
base_mirrors=/dev/null`

	cfg, err := ParseMintConfig(strings.NewReader(mockMintConf))
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if cfg.Codename != "wilma" {
		t.Errorf("esperava codename 'wilma', obteve '%s'", cfg.Codename)
	}
	if cfg.BaseCodename != "noble" {
		t.Errorf("esperava base_codename 'noble', obteve '%s'", cfg.BaseCodename)
	}
}
