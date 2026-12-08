package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func TestSecretEditorRequests(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("editor fixture requires a POSIX shell")
	}

	const namespace = "sandbox"
	const name = "demo-settings"
	const collection = "/api/v1/namespaces/" + namespace + "/secrets"

	tests := []struct {
		name       string
		input      string
		editor     string
		wantMethod string
		wantPath   string
		wantData   map[string][]byte
	}{
		{
			name:       "create strips comments",
			input:      name + "\n\n",
			editor:     "printf '%s\\n' '#DISABLED=old' '  # commented=value' 'LABEL=Demo #2' > \"$1\"",
			wantMethod: http.MethodPost,
			wantPath:   collection,
			wantData:   map[string][]byte{"LABEL": []byte("Demo #2")},
		},
		{
			name:       "edit replaces data",
			editor:     "printf '%s\\n' '# LABEL=old' 'EMPTY=' > \"$1\"",
			wantMethod: http.MethodPut,
			wantPath:   collection + "/" + name,
			wantData:   map[string][]byte{"EMPTY": []byte("")},
		},
		{
			name:   "adding a comment makes no API request",
			editor: "printf '%s\\n' '# NOTE=ignore' >> \"$1\"",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("TMPDIR", dir)
			editor := filepath.Join(dir, "editor")
			if err := os.WriteFile(editor, []byte("#!/bin/sh\n"+test.editor+"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("EDITOR", editor)

			const resourceVersion = "42"
			original := v1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, ResourceVersion: resourceVersion},
				Type:       v1.SecretTypeOpaque,
				Data: map[string][]byte{
					"LABEL":      []byte("old"),
					"LABEL_KEY":  []byte("demo"),
					"LABEL_NAME": []byte("demo"),
				},
			}
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != test.wantMethod || r.URL.Path != test.wantPath {
					t.Errorf("request = %s %s, want %s %s", r.Method, r.URL.Path, test.wantMethod, test.wantPath)
				}
				var secret v1.Secret
				if err := json.NewDecoder(r.Body).Decode(&secret); err != nil {
					t.Errorf("decode Secret request: %v", err)
				}
				if secret.Name != name || secret.Namespace != namespace || secret.Type != v1.SecretTypeOpaque {
					t.Error("request has unexpected Secret metadata")
				}
				if r.Method == http.MethodPut && secret.ResourceVersion != resourceVersion {
					t.Error("update dropped the Secret resource version")
				}
				if !maps.EqualFunc(secret.Data, test.wantData, bytes.Equal) {
					t.Error("request has unexpected Secret data")
				}
				secret.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(&secret); err != nil {
					t.Errorf("encode Secret response: %v", err)
				}
			}))
			t.Cleanup(server.Close)

			client, err := kubernetes.NewForConfig(&rest.Config{
				Host:          server.URL,
				ContentConfig: rest.ContentConfig{ContentType: "application/json"},
			})
			if err != nil {
				t.Fatal(err)
			}

			if test.input != "" {
				path := filepath.Join(dir, "stdin")
				if err := os.WriteFile(path, []byte(test.input), 0600); err != nil {
					t.Fatal(err)
				}
				input, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				previous := os.Stdin
				os.Stdin = input
				t.Cleanup(func() {
					os.Stdin = previous
					input.Close()
				})
				addSecret(client, namespace)
			} else {
				editSecret(client, namespace, original)
			}

			var wantRequests int32
			if test.wantMethod != "" {
				wantRequests = 1
			}
			if got := requests.Load(); got != wantRequests {
				t.Errorf("got %d API requests, want %d", got, wantRequests)
			}
		})
	}
}
