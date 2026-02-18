// main.go

package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// START_STYLES

var (
	titleStyle        = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Background(lipgloss.Color("#7D56F4")).Padding(0, 1).MarginBottom(1)
	itemStyle         = lipgloss.NewStyle().PaddingLeft(2)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("205")).Bold(true)
)

// END_STYLES

// START_APPLICATION_STATE
type screen int

const (
	screenMenu screen = iota
	screenRegister
	screenStore
	screenRead
	screenTamper
)

// END_APPLICATION_STATE

// START_BUBBLE_TEA_MODEL
type model struct {
	screen  screen
	cursor  int
	choices []string
}

func initialModel() model {
	return model{
		screen:  screenMenu,
		choices: []string{"Register User", "Store Note", "Read Note", "Tamper Data", "Delete User", "Exit"},
		cursor:  0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	// Handle Key Presses
	case tea.KeyMsg:
		switch msg.String() {
		// Global Quit Keys
		case "ctrl+c", "q":
			return m, tea.Quit

			// Menu Navigation
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

			// Menu Selection
		case "enter", " ":
			if m.screen == screenMenu {
				switch m.cursor {
				case 0:
				// TODO: Switch to Register Screen
				case 5:
					return m, tea.Quit
				}
			}

		}
	}
	return m, nil
}

func (m model) View() string {
	s := "\n"

	// Render Title
	s += titleStyle.Render("CS6411 Assignment 1 - Secure Drop Vault") + "\n\n"

	// Render Menu
	if m.screen == screenMenu {
		for i, choice := range m.choices {
			cursor := " "
			if m.cursor == i {
				cursor = ">"
				s += selectedItemStyle.Render(fmt.Sprintf("%s %s", cursor, choice)) + "\n"
			} else {
				s += itemStyle.Render(fmt.Sprintf("%s %s", cursor, choice)) + "\n"
			}
		}
		s += "\n(Press q to quit)\n"
	}

	return s
}

// END_BUBBLE_TEA_MODEL

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error starting program: %v", err)
		os.Exit(1)
	}
}
