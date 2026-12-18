package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestBackupSecrets(t *testing.T) {
	dir := filepath.Join(t.TempDir(), sanitizeFileName("arn:aws:eks:eu-west-1:123:cluster/prod"))

	secrets := []v1.Secret{
		{
			ObjectMeta: metav1.ObjectMeta{Name: "db"},
			Data: map[string][]byte{
				"PASSWORD": []byte("s3cret"),
				"USER":     []byte("app"),
			},
		},
		{ObjectMeta: metav1.ObjectMeta{Name: "empty"}},
	}

	n, err := backupSecrets(dir, secrets)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("backed up %d secrets, want 2", n)
	}
	if filepath.Base(dir) != "arn_aws_eks_eu-west-1_123_cluster_prod" {
		t.Fatalf("unexpected dir name %q", filepath.Base(dir))
	}

	got, err := os.ReadFile(filepath.Join(dir, "db.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "PASSWORD=s3cret\nUSER=app\n"; string(got) != want {
		t.Fatalf("db.txt = %q, want %q", got, want)
	}

	got, err = os.ReadFile(filepath.Join(dir, "empty.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("empty.txt = %q, want empty", got)
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0700 {
			t.Fatalf("dir perm = %o, want 700", perm)
		}
		info, err = os.Stat(filepath.Join(dir, "db.txt"))
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0600 {
			t.Fatalf("file perm = %o, want 600", perm)
		}
	}
}

func TestSanitizeFileName(t *testing.T) {
	for in, want := range map[string]string{
		"kind-dev": "kind-dev",
		"a/b:c":    "a_b_c",
		"..":       "_",
		"":         "_",
	} {
		if got := sanitizeFileName(in); got != want {
			t.Errorf("sanitizeFileName(%q) = %q, want %q", in, got, want)
		}
	}
}
