// Copyright (c) 2026 SpaceTent
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io/ioutil"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

// banner is "k8sec" in the figlet Graffiti font, shown at the top of -h.
const banner = ` __     ______
|  | __/  __  \  ______ ____   ____
|  |/ />      < /  ___// __ \_/ ___\
|    </   --   \\___ \\  ___/\  \___
|__|_ \______  /____  >\___  >\___  >
     \/      \/     \/     \/     \/
`

var VERSION = "Development"
var BUILDTIME = ""

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "%s\n", banner)
		fmt.Fprintf(os.Stderr, "k8sec: TUI-based Kubernetes Secret editor\n")
		fmt.Fprintf(os.Stderr, "Version: %s\n", VERSION)
		fmt.Fprintf(os.Stderr, "BuildTime: %s\n", BUILDTIME)
		fmt.Fprintf(os.Stderr, "\nUsage of k8sec:\n")
		flag.PrintDefaults()
	}

	nsFlag := flag.String("n", "", "namespace to use (overrides NAMESPACE env var, defaults to 'default')")
	versionFlag := flag.Bool("version", false, "print the version and exit")
	backupFlag := flag.Bool("backup", false, "write every secret in the namespace to <cluster>/<secret>.txt in plain text and exit")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("k8sec %s\n", VERSION)
		return
	}

	client := mustClient()
	ns := getNamespace(*nsFlag)
	secrets := listSecrets(client, ns)

	if *backupFlag {
		dir := sanitizeFileName(currentClusterName())
		n, err := backupSecrets(dir, secrets)
		must(err)
		fmt.Printf("Backed up %d secret(s) from namespace %s to %s/\n", n, ns, dir)
		return
	}
	selected, add := selectSecret(secrets)

	if add {
		addSecret(client, ns)
	} else {
		editSecret(client, ns, selected)
	}
}

func kubeconfigPath() string {
	return filepath.Join(os.Getenv("HOME"), ".kube", "config")
}

func mustClient() *kubernetes.Clientset {
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath())
	must(err)
	client, err := kubernetes.NewForConfig(config)
	must(err)
	return client
}

// currentClusterName returns the cluster name of the current kubeconfig context,
// falling back to the context name when the context has no cluster.
func currentClusterName() string {
	cfg, err := clientcmd.LoadFromFile(kubeconfigPath())
	must(err)

	ctxName := cfg.CurrentContext
	if ctx, ok := cfg.Contexts[ctxName]; ok && ctx.Cluster != "" {
		return ctx.Cluster
	}
	if ctxName == "" {
		return "cluster"
	}
	return ctxName
}

// sanitizeFileName makes a name safe to use as a single path element.
// Cluster names such as EKS ARNs contain ':' and '/'.
func sanitizeFileName(name string) string {
	name = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '_'
		}
		if r < 0x20 {
			return '_'
		}
		return r
	}, name)
	if name == "" || name == "." || name == ".." {
		return "_"
	}
	return name
}

// backupSecrets writes each secret to dir/<name>.txt in the same KEY=VALUE
// format the editor uses. The files hold plaintext secrets, so the directory
// is created 0700 and each file 0600.
func backupSecrets(dir string, secrets []v1.Secret) (int, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return 0, err
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return 0, err
	}

	for i, s := range secrets {
		path := filepath.Join(dir, sanitizeFileName(s.Name)+".txt")
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		if err != nil {
			return i, err
		}
		if err := f.Chmod(0600); err != nil {
			f.Close()
			return i, err
		}
		if _, err := f.WriteString(secretToEnv(s)); err != nil {
			f.Close()
			return i, err
		}
		if err := f.Close(); err != nil {
			return i, err
		}
	}
	return len(secrets), nil
}

func getNamespace(flagNS string) string {
	if flagNS != "" {
		return flagNS
	}
	ns := os.Getenv("NAMESPACE")
	if ns == "" {
		ns = "default"
	}
	return ns
}

func listSecrets(client *kubernetes.Clientset, ns string) []v1.Secret {
	list, err := client.CoreV1().Secrets(ns).List(context.TODO(), metav1.ListOptions{})
	must(err)

	return list.Items
}

func selectSecret(secrets []v1.Secret) (v1.Secret, bool) {
	if len(secrets) == 0 {
		fmt.Println("No secrets found in namespace.")
		fmt.Println("Press 'a' to add a new secret, or 'ctrl+c' to quit.")
	}

	items := make([]list.Item, len(secrets))
	for i, s := range secrets {
		items[i] = item{secret: s}
	}

	m := model{
		list: list.New(items, list.NewDefaultDelegate(), 0, 0),
	}
	m.list.Title = "Select a secret to edit ('a' to add new)"

	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	must(err)

	res := finalModel.(model)
	if res.addMode {
		return v1.Secret{}, true
	}

	sel := res.selected
	if sel == nil {
		fmt.Println("No secret selected.")
		os.Exit(0)
	}

	return *sel, false
}

func editSecret(client *kubernetes.Clientset, ns string, secret v1.Secret) {
	env := secretToEnv(secret)

	tmpFile := writeTemp(env)
	defer os.Remove(tmpFile)

	openEditor(tmpFile)

	updatedEnv := readEnv(tmpFile)

	if !hasChanges(secret.Data, updatedEnv) {
		fmt.Println("no changes")
		return
	}

	updateSecret(client, ns, secret, updatedEnv)
}

func hasChanges(old, new map[string][]byte) bool {
	if len(old) != len(new) {
		return true
	}
	for k, v := range old {
		newV, ok := new[k]
		if !ok || string(v) != string(newV) {
			return true
		}
	}
	return false
}

// isCommentKey reports whether key is a comment key such as _S3: a note about
// the key S3 and the keys starting with S3_.
func isCommentKey(key string) bool {
	return len(key) > 1 && key[0] == '_'
}

// secretToEnv renders a Secret as sorted KEY=VALUE lines. Keys sharing a
// prefix before the first _ are grouped, with blank lines between groups.
// A comment key _X is written directly above the first key that is X or
// starts with X_; comment keys that match nothing go at the top.
func secretToEnv(secret v1.Secret) string {
	var keys, comments []string
	for _, key := range slices.Sorted(maps.Keys(secret.Data)) {
		if isCommentKey(key) {
			comments = append(comments, key)
		} else {
			keys = append(keys, key)
		}
	}

	prefixCounts := make(map[string]int)
	for _, key := range keys {
		if prefix, _, ok := strings.Cut(key, "_"); ok && prefix != "" {
			prefixCounts[prefix]++
		}
	}
	groups := make(map[string]string, len(keys))
	for _, key := range keys {
		if prefix, _, ok := strings.Cut(key, "_"); ok && prefixCounts[prefix] >= 2 {
			groups[key] = prefix
		}
	}

	// Attach each comment to its target. Ungrouped keys a comment matches
	// join the prefix group named after the comment if there is one (so _S3
	// keeps S3 with the S3_ group), otherwise they form that comment's own
	// group. Comments are sorted, so the broadest comment claims them first.
	before := make(map[string][]string)
	var orphans []string
	for _, comment := range comments {
		target := comment[1:]
		matched := false
		for _, key := range keys {
			if key != target && !strings.HasPrefix(key, target+"_") {
				continue
			}
			if !matched {
				before[key] = append(before[key], comment)
				matched = true
			}
			if groups[key] == "" {
				if prefixCounts[target] >= 2 {
					groups[key] = target
				} else {
					groups[key] = comment
				}
			}
		}
		if !matched {
			orphans = append(orphans, comment)
		}
	}

	// Keep each group together at the position of its first key. A key such
	// as SERVICEX sorts between SERVICE and SERVICE_NAME and would otherwise
	// split a group. Ungrouped keys keep their own position.
	position := make(map[string]int, len(keys))
	for i, key := range keys {
		position[key] = i
		if group := groups[key]; group != "" {
			if first, ok := position["\x00"+group]; ok {
				position[key] = first
			} else {
				position["\x00"+group] = i
			}
		}
	}
	slices.SortStableFunc(keys, func(a, b string) int {
		return position[a] - position[b]
	})

	var b strings.Builder
	for _, comment := range orphans {
		fmt.Fprintf(&b, "%s=%s\n", comment, secret.Data[comment])
	}
	started := len(orphans) > 0
	previousGroup := "\x00orphans"
	for _, key := range keys {
		group := groups[key]
		if started && group != previousGroup {
			b.WriteByte('\n')
		}
		for _, comment := range before[key] {
			fmt.Fprintf(&b, "%s=%s\n", comment, secret.Data[comment])
		}
		fmt.Fprintf(&b, "%s=%s\n", key, secret.Data[key])
		previousGroup = group
		started = true
	}

	return b.String()
}

func writeTemp(content string) string {
	tmp, err := ioutil.TempFile("", "ksec-*.env")
	must(err)

	err = os.Chmod(tmp.Name(), 0600)
	must(err)

	_, err = tmp.WriteString(content)
	must(err)

	tmp.Close()
	return tmp.Name()
}

func openEditor(file string) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nano"
	}

	cmd := exec.Command(editor, file)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	must(err)
}

func readEnv(file string) map[string][]byte {
	out := make(map[string][]byte)

	content, err := os.ReadFile(file)
	must(err)

	for line := range strings.SplitSeq(string(content), "\n") {
		line = strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if key, value, ok := strings.Cut(line, "="); ok {
			out[key] = []byte(value)
		}
	}

	return out
}

func updateSecret(client *kubernetes.Clientset, ns string, secret v1.Secret, data map[string][]byte) {
	secret.Data = data

	_, err := client.CoreV1().Secrets(ns).Update(context.TODO(), &secret, metav1.UpdateOptions{})
	must(err)

	fmt.Printf("Secret %s updated.\n", secret.Name)
}

func addSecret(client *kubernetes.Clientset, ns string) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter secret name: must be lowercase alphanumeric, '-' or '_': ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	if name == "" {
		fmt.Println("Secret name cannot be empty.")
		return
	}

	fmt.Printf("Enter namespace [%s]: ", ns)
	newNs, _ := reader.ReadString('\n')
	newNs = strings.TrimSpace(newNs)
	if newNs == "" {
		newNs = ns
	}

	secret := v1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: newNs,
		},
		Type: v1.SecretTypeOpaque,
		Data: make(map[string][]byte),
	}

	tmpFile := writeTemp("")
	defer os.Remove(tmpFile)

	openEditor(tmpFile)

	data := readEnv(tmpFile)
	if len(data) == 0 {
		fmt.Println("no changes")
		return
	}

	secret.Data = data
	_, err := client.CoreV1().Secrets(newNs).Create(context.TODO(), &secret, metav1.CreateOptions{})
	must(err)

	fmt.Printf("Secret %s created in namespace %s.\n", name, newNs)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
