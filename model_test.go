package main

import (
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestSecretListActions(t *testing.T) {
	items := []list.Item{
		item{secret: v1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "first"}}},
		item{secret: v1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "second"}}},
	}

	tests := []struct {
		name         string
		keys         []tea.KeyMsg
		wantSelected string
		wantAdd      bool
	}{
		{
			name:         "down and enter opens the highlighted Secret",
			keys:         []tea.KeyMsg{{Type: tea.KeyDown}, {Type: tea.KeyEnter}},
			wantSelected: "second",
		},
		{
			name:    "a starts creation",
			keys:    []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune{'a'}}},
			wantAdd: true,
		},
		{
			name: "control c quits without selecting",
			keys: []tea.KeyMsg{{Type: tea.KeyCtrlC}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var current tea.Model = model{list: list.New(items, list.NewDefaultDelegate(), 80, 24)}
			var command tea.Cmd
			for _, key := range test.keys {
				current, command = current.Update(key)
			}
			if command == nil {
				t.Fatal("expected a quit command")
			}
			if _, ok := command().(tea.QuitMsg); !ok {
				t.Fatal("expected a quit message")
			}

			result := current.(model)
			if result.addMode != test.wantAdd {
				t.Errorf("add mode = %v, want %v", result.addMode, test.wantAdd)
			}
			var selected string
			if result.selected != nil {
				selected = result.selected.Name
			}
			if selected != test.wantSelected {
				t.Errorf("selected %q, want %q", selected, test.wantSelected)
			}
		})
	}
}
