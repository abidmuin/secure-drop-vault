// main.go

package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// START_STYLES

var (
	titleStyle        = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Background(lipgloss.Color("#7D56F4")).Padding(0, 1).MarginBottom(1)
	itemStyle         = lipgloss.NewStyle().PaddingLeft(2)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("205")).Bold(true)

	// INPUT STYLES
	focusedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	blurredStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	noStyle      = lipgloss.NewStyle()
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
	screenResult
)

// END_APPLICATION_STATE

// START_BUBBLE_TEA_MODEL
type model struct {
	screen  screen
	cursor  int
	choices []string

	// REGISTRATION INPUT
	inputs     []textinput.Model
	focusIndex int

	// RESULT MESSAGE
	resultMsg string
}

func initialModel() model {
	// INITIALIZATION
	inputs := make([]textinput.Model, 3)

	// 1. USERNAME
	inputs[0] = textinput.New()
	inputs[0].Placeholder = "Please enter username"
	inputs[0].Focus()
	inputs[0].Prompt = "Username: "
	inputs[0].CharLimit = 20

	// 2. PASSWORD
	inputs[1] = textinput.New()
	inputs[1].Placeholder = "Please enter password"
	inputs[1].EchoMode = textinput.EchoPassword
	inputs[1].Prompt = "Password: "
	inputs[1].CharLimit = 20

	// 1. HASH MODE
	inputs[2] = textinput.New()
	inputs[2].Placeholder = "SHA256"
	inputs[2].Prompt = "Hash Mode (SHA256): "
	inputs[2].CharLimit = 6

	return model{
		screen:  screenMenu,
		choices: []string{"Register User", "Store Note", "Read Note", "Tamper Data", "Delete User", "Exit"},
		cursor:  0, inputs: inputs, focusIndex: 0,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		// Global Quit Keys
		case "ctrl+c", "q":
			if m.screen == screenMenu {
				return m, tea.Quit
			}

		case "esc":
			m.screen = screenMenu
			return m, nil

			// MENU NAVIGATION
		case "enter", " ":
			if m.screen == screenMenu {
				switch m.cursor {
				case 0:
					m.screen = screenRegister
				case 5:
					return m, tea.Quit
				}
			} else if m.screen == screenResult {
				m.screen = screenMenu
			} else if m.screen == screenRegister {
				// FORM SUBMISSION
				if m.focusIndex == len(m.inputs)-1 {
					// TODO: REGISTRATION TRIGGER LOGIC
					username := m.inputs[0].Value()
					// password := m.inputs[1].Value()
					hashMode := m.inputs[2].Value()

					salt, err := generateRandomBytes(16)

					if err != nil {
						m.resultMsg = "Error generating salt: " + err.Error()
					} else {
						vaultData := VaultData{
							Username: username,
							Salt:     salt, HashMode: hashMode,
						}
						if err := saveVault(vaultData); err != nil {
							m.resultMsg = "Error saving vault: " + err.Error()
						} else {
							m.resultMsg = fmt.Sprintf("User Registered Successfully!\n\nGenerated Salt: %s\n\n(Press ENTER to return to menu)", salt)
						}
					}

					m.screen = screenResult

					m.inputs[0].SetValue("")
					m.inputs[1].SetValue("")
					m.inputs[2].SetValue("")
					m.focusIndex = 0
				} else {
					m.focusIndex++
				}
			}

		case "up", "k":
			if m.screen == screenMenu && m.cursor > 0 {
				m.cursor--
			} else if m.screen == screenRegister && m.focusIndex > 0 {
				m.focusIndex--
			}

		case "down", "j":
			if m.screen == screenMenu && m.cursor < len(m.choices)-1 {
				m.cursor++
			} else if m.screen == screenRegister && m.focusIndex < len(m.inputs)-1 {
				m.focusIndex++
			}
		}
	}

	cmd := m.updateInputs(msg)
	return m, cmd
}

// HELPER: UPDATE INPUT FIELDS
func (m *model) updateInputs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(m.inputs))

	if m.screen == screenRegister {
		for i := range m.inputs {
			m.inputs[i].Cursor.Style = noStyle

			if i == m.focusIndex {
				m.inputs[i].Cursor.Style = focusedStyle
				m.inputs[i].TextStyle = focusedStyle
				m.inputs[i].PromptStyle = focusedStyle
				m.inputs[i].Focus()
			} else {
				m.inputs[i].Blur()
				m.inputs[i].TextStyle = noStyle
				m.inputs[i].PromptStyle = noStyle
			}

			m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
		}
	}
	return tea.Batch(cmds...)
}

func (m model) View() string {
	s := "\n"
	s += titleStyle.Render("CS6411 Assignment#1 - Secure Drop Vault") + "\n\n"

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
	} else if m.screen == screenRegister {
		s += lipgloss.NewStyle().Bold(true).MarginBottom(1).Render("USER REGISTRATION") + "\n"

		for i := range m.inputs {
			s += m.inputs[i].View() + "\n"
		}

		s += "\n(Press ESC to Cancel, ENTER to Submit)\n"
	} else if m.screen == screenResult {
		s += lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2).Foreground(lipgloss.Color("205")).Render(m.resultMsg) + "\n"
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
