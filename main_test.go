package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	v1 "k8s.io/api/core/v1"
)

func TestSecretToEnv(t *testing.T) {
	secret := v1.Secret{Data: map[string][]byte{
		"RANDOMAPI_NAME":      []byte("Demo #2"),
		"LOGGING":             []byte("on"),
		"RANDOMAPI_CLIENT_ID": []byte("demo=id"),
		"APP_TOKEN":           []byte("demo"),
		"Z_DEBUG":             []byte("on"),
		"RANDOMAPI_KEY":       []byte("demo"),
		"APP_NAME":            []byte("demo"),
		"OTHER_PORT":          []byte("1234"),
		"SERVICE":             []byte("enabled"),
		"SERVICE_NAME":        []byte(""),
	}}
	want := `APP_NAME=demo
APP_TOKEN=demo

LOGGING=on
OTHER_PORT=1234

RANDOMAPI_CLIENT_ID=demo=id
RANDOMAPI_KEY=demo
RANDOMAPI_NAME=Demo #2

SERVICE=enabled
SERVICE_NAME=
Z_DEBUG=on
`
	if got := secretToEnv(secret); got != want {
		t.Errorf("editor content = %q, want %q", got, want)
	}
}

func TestReadEnv(t *testing.T) {
	largeValue := strings.Repeat("x", 70*1024)
	content := "#DSN=disabled\r\n" +
		"  \t# LOGGING=on\n" +
		"\n" +
		"LARGE=" + largeValue + "\n" +
		"PASSWORD= #part=value \r\n" +
		"EMPTY="
	file := filepath.Join(t.TempDir(), "secret.env")
	if err := os.WriteFile(file, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"LARGE":    largeValue,
		"PASSWORD": " #part=value ",
		"EMPTY":    "",
	}
	got := readEnv(file)
	if len(got) != len(want) {
		t.Errorf("readEnv returned %d keys, want %d", len(got), len(want))
	}
	for key, expected := range want {
		value, ok := got[key]
		if !ok || string(value) != expected {
			t.Errorf("readEnv returned the wrong value for %s", key)
		}
	}
}
