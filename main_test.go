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

func TestSecretToEnvComments(t *testing.T) {
	tests := []struct {
		name string
		data map[string]string
		want string
	}{
		{
			name: "group comment sits above its group",
			data: map[string]string{"_S3": "note", "S3_USER": "Mark", "S3_PASSWORD": "blah", "S3_SERVER": "blah", "S3_BOB": "muppet", "PORT": "80"},
			want: "PORT=80\n\n_S3=note\nS3_BOB=muppet\nS3_PASSWORD=blah\nS3_SERVER=blah\nS3_USER=Mark\n",
		},
		{
			name: "comment on a single key gets its own block",
			data: map[string]string{"_DATABASE_URL": "note", "DATABASE_URL": "pg", "LOG_LEVEL": "info", "PORT": "80"},
			want: "_DATABASE_URL=note\nDATABASE_URL=pg\n\nLOG_LEVEL=info\nPORT=80\n",
		},
		{
			name: "prefix comment on a lone key",
			data: map[string]string{"_DATABASE": "note", "DATABASE_URL": "pg", "PORT": "80"},
			want: "_DATABASE=note\nDATABASE_URL=pg\n\nPORT=80\n",
		},
		{
			name: "bare key and lone prefixed key form one block",
			data: map[string]string{"_SERVICE": "note", "SERVICE": "on", "SERVICE_NAME": "svc", "APP": "a", "Z": "z"},
			want: "APP=a\n\n_SERVICE=note\nSERVICE=on\nSERVICE_NAME=svc\n\nZ=z\n",
		},
		{
			name: "orphan comment goes to the top",
			data: map[string]string{"_NOTES": "owned by platform", "PORT": "80"},
			want: "_NOTES=owned by platform\n\nPORT=80\n",
		},
		{
			name: "only orphan comments",
			data: map[string]string{"_B": "two", "_A": "one"},
			want: "_A=one\n_B=two\n",
		},
		{
			name: "comment on a key inside a group stays inline",
			data: map[string]string{"_S3_USER": "note", "S3_BOB": "muppet", "S3_USER": "Mark"},
			want: "S3_BOB=muppet\n_S3_USER=note\nS3_USER=Mark\n",
		},
		{
			name: "comments sharing a target are sorted",
			data: map[string]string{"_S3_BOB": "bob", "_S3": "group", "S3_BOB": "muppet", "S3_USER": "Mark"},
			want: "_S3=group\n_S3_BOB=bob\nS3_BOB=muppet\nS3_USER=Mark\n",
		},
		{
			name: "keys sorting between a comment's matches don't split its block",
			data: map[string]string{"_SERVICE": "note", "SERVICE": "on", "SERVICEX": "x", "SERVICE_NAME": "svc"},
			want: "_SERVICE=note\nSERVICE=on\nSERVICE_NAME=svc\n\nSERVICEX=x\n",
		},
		{
			name: "bare key joins its prefix group under the comment",
			data: map[string]string{"_S3": "note", "S3": "on", "S3_A": "a", "S3_B": "b", "Z": "z"},
			want: "_S3=note\nS3=on\nS3_A=a\nS3_B=b\n\nZ=z\n",
		},
		{
			name: "lone underscore is an ordinary key",
			data: map[string]string{"_": "u", "A": "a"},
			want: "A=a\n_=u\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := make(map[string][]byte, len(test.data))
			for k, v := range test.data {
				data[k] = []byte(v)
			}
			if got := secretToEnv(v1.Secret{Data: data}); got != test.want {
				t.Errorf("editor content = %q, want %q", got, test.want)
			}
		})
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
