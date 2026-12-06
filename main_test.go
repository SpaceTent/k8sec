package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
