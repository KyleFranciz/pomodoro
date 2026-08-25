package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/KyleFranciz/pomodoro/config"
	"github.com/KyleFranciz/pomodoro/timer"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Screen - for the different screens that will be displayed to the user
type Screen int

// screens to select from (enum)
const (
	PresetSelect Screen = iota
	CustomPresetInput
	TimerRunning
)

// default msg that helps update the state of the tick function
type tickMsg struct{}

// made model struct for the application state
type model struct {
	// all UI-only state can be held bellow here
	timer         timer.Timer // timer struct from other package
	screen        Screen      // screen that the user sees in the application
	selectedIndex int         // index of the current screen
	width         int
	height        int
	progress      progress.Model
	textinput     textinput.Model

	customStep  int
	customName  string
	customWork  string
	customBreak string
	customError string
}

// Style variables to assign to the different text
var (
	mainTitleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0"))
	secondTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0"))
	mutedStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	activeStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	timeStyle        = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14"))
	pausedTimeStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("9"))
)

// func to help w/ formating the countdown time
func formatDuration(currentTime time.Duration) string {
	// keep the formating in bounce
	if currentTime < 0 {
		currentTime = 0
	}
	minutes := int(currentTime / time.Minute)
	seconds := int((currentTime % time.Minute) / time.Second)
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// screen - view of the screen for selecting focus time
func (m model) presetView() string {
	var sb strings.Builder
	sb.WriteString(mainTitleStyle.Render(` ▄███████▄   ▄██████▄  ███▄▄▄▄      ▄████████ ████████▄
██▀     ▄██ ███    ███ ███▀▀▀██▄   ███    ███ ███   ▀███
      ▄███▀ ███    ███ ███   ███   ███    █▀  ███    ███
 ▀█▀▄███▀▄▄ ███    ███ ███   ███  ▄███▄▄▄     ███    ███
  ▄███▀   ▀ ███    ███ ███   ███ ▀▀███▀▀▀     ███    ███
▄███▀       ███    ███ ███   ███   ███    █▄  ███    ███
███▄     ▄█ ███    ███ ███   ███   ███    ███ ███   ▄███
 ▀████████▀  ▀██████▀   ▀█   █▀    ██████████ ████████▀
                                                         `))
	sb.WriteString("\n\n")
	sb.WriteString("How long do you want to zone in for:\n\n")

	for i, p := range config.Presets {
		line := fmt.Sprintf("%s  %s work / %s break", p.Name, formatDuration(p.Work), formatDuration(p.Break))
		if i == m.selectedIndex {
			fmt.Fprintf(&sb, "%s %s\n", activeStyle.Render("▸"), activeStyle.Render(line))
			continue
		}
		fmt.Fprintf(&sb, "  %s\n", line)
	}

	customIndex := len(config.Presets)

	if customIndex == m.selectedIndex {
		fmt.Fprintf(&sb, "%s %s\n", activeStyle.Render("▸"), activeStyle.Render("Custom Time"))
	} else {
		fmt.Fprintf(&sb, "  %s\n", "Custom Time")
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, sb.String())
}

// view for custom selection
func (m model) customTimerView() string {
	prompt := config.CustomPresets[m.customStep]

	parts := []string{
		mainTitleStyle.Render(` ▄████████ ███    █▄     ▄████████     ███      ▄██████▄    ▄▄▄▄███▄▄▄▄            ███      ▄█    ▄▄▄▄███▄▄▄▄      ▄████████ 
███    ███ ███    ███   ███    ███ ▀█████████▄ ███    ███ ▄██▀▀▀███▀▀▀██▄      ▀█████████▄ ███  ▄██▀▀▀███▀▀▀██▄   ███    ███ 
███    █▀  ███    ███   ███    █▀     ▀███▀▀██ ███    ███ ███   ███   ███         ▀███▀▀██ ███▌ ███   ███   ███   ███    █▀  
███        ███    ███   ███            ███   ▀ ███    ███ ███   ███   ███          ███   ▀ ███▌ ███   ███   ███  ▄███▄▄▄     
███        ███    ███ ▀███████████     ███     ███    ███ ███   ███   ███          ███     ███▌ ███   ███   ███ ▀▀███▀▀▀     
███    █▄  ███    ███          ███     ███     ███    ███ ███   ███   ███          ███     ███  ███   ███   ███   ███    █▄  
███    ███ ███    ███    ▄█    ███     ███     ███    ███ ███   ███   ███          ███     ███  ███   ███   ███   ███    ███ 
████████▀  ████████▀   ▄████████▀     ▄████▀    ▀██████▀   ▀█   ███   █▀          ▄████▀   █▀    ▀█   ███   █▀    ██████████ 
                                                                                                                            `),
		"",
		prompt,
		m.textinput.View(), // TODO: Make the text input styled better
	}

	if m.customError != "" {
		parts = append(parts, "", pausedTimeStyle.Render(m.customError))
	}

	parts = append(parts, "", mutedStyle.Render("enter next • esc back • q quit"))
	content := strings.Join(parts, "\n")

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// screen for showing the countdown
func (m model) timerView() string {
	// timer style state
	currentTimeStyle := timeStyle

	status := ` ▄█     █▄   ▄██████▄     ▄████████    ▄█   ▄█▄         ▄████████    ▄████████    ▄████████    ▄█    █▄
███     ███ ███    ███   ███    ███   ███ ▄███▀        ███    ███   ███    ███   ███    ███   ███    ███
███     ███ ███    ███   ███    ███   ███▐██▀          ███    █▀    ███    █▀    ███    █▀    ███    ███
███     ███ ███    ███  ▄███▄▄▄▄██▀  ▄█████▀           ███         ▄███▄▄▄       ███         ▄███▄▄▄▄███▄▄
███     ███ ███    ███ ▀▀███▀▀▀▀▀   ▀▀█████▄         ▀███████████ ▀▀███▀▀▀     ▀███████████ ▀▀███▀▀▀▀███▀
███     ███ ███    ███ ▀███████████   ███▐██▄                 ███   ███    █▄           ███   ███    ███
███ ▄█▄ ███ ███    ███   ███    ███   ███ ▀███▄         ▄█    ███   ███    ███    ▄█    ███   ███    ███
 ▀███▀███▀   ▀██████▀    ███    ███   ███   ▀█▀       ▄████████▀    ██████████  ▄████████▀    ███    █▀
                         ███    ███   ▀                                                                    `
	if m.timer.Mode == timer.Break {
		status = `▀█████████▄     ▄████████    ▄████████    ▄████████    ▄█   ▄█▄
  ███    ███   ███    ███   ███    ███   ███    ███   ███ ▄███▀
  ███    ███   ███    ███   ███    █▀    ███    ███   ███▐██▀
 ▄███▄▄▄██▀   ▄███▄▄▄▄██▀  ▄███▄▄▄       ███    ███  ▄█████▀
▀▀███▀▀▀██▄  ▀▀███▀▀▀▀▀   ▀▀███▀▀▀     ▀███████████ ▀▀█████▄
  ███    ██▄ ▀███████████   ███    █▄    ███    ███   ███▐██▄
  ███    ███   ███    ███   ███    ███   ███    ███   ███ ▀███▄
▄█████████▀    ███    ███   ██████████   ███    █▀    ███   ▀█▀
               ███    ███                             ▀         `
	}

	state := "Running"
	if !m.timer.Running {
		state = "Paused"
		currentTimeStyle = pausedTimeStyle
	}

	bar := m.progress.ViewAs(m.timer.Progress())

	content := strings.Join([]string{
		secondTitleStyle.Render(status),
		"",
		currentTimeStyle.Render(formatDuration(m.timer.Remaining)),
		"",
		mutedStyle.Render(state),
		// TODO: Make sure that the bar is at the bottom of the timer view so that it looks better for UI
		bar,
	}, "\n")

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// scheduleNextTick - updates the application on the current state of the app
func scheduleNextTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg{}
	})
}

// handling the timer screen
func (m model) handleTick() (tea.Model, tea.Cmd) {
	// only tick while the timer screen is active
	if m.screen != TimerRunning {
		return m, nil
	}

	m.timer = m.timer.Tick()
	return m, scheduleNextTick()
}

// handleKey presses for the different screens
func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	}

	// swtich case to handle the different screens
	switch m.screen {
	case PresetSelect:
		// handle key presses on the preset select screen
		return m.handlePresetKey(msg)
	case CustomPresetInput:
		return m.handleCustomPresetKey(msg)
	case TimerRunning:
		// handle key presses on the timer screen
		return m.handleTimerKey(msg)

	}
	return m, nil
}

// func to handle key presses on the preset view
func (m model) handlePresetKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	maxIndex := len(config.Presets)

	switch msg.String() {
	case "down":
		if m.selectedIndex < maxIndex {
			// higher index is lower in the presets
			m.selectedIndex++
		}
	case "up":
		// lower index is higher in the presets
		if m.selectedIndex > 0 {
			m.selectedIndex--
		}
	case "enter":
		if m.selectedIndex == len(config.Presets) {
			m.screen = CustomPresetInput
			m.customStep = 0
			m.customName = ""
			m.customWork = ""
			m.customBreak = ""
			m.customError = ""
			m.textinput.SetValue("")
			m.textinput.Placeholder = "My focus session"
			m.textinput.Focus()
			return m, textinput.Blink
		}

		p := config.Presets[m.selectedIndex]
		m.timer = timer.New(p.Work, p.Break) // creates a new timer with the work and break times set from the preset
		m.screen = TimerRunning              // go to the timer running screen
		return m, scheduleNextTick()         // let the app know what's going on
	}
	return m, nil
}

func (m model) handleCustomPresetKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = PresetSelect
		m.customError = ""
		return m, nil
	case "enter":
		value := strings.TrimSpace(m.textinput.Value())
		if value == "" {
			m.customError = "Please enter a value."
			return m, nil
		}

		switch m.customStep {
		case 0:
			m.customName = value
			m.customStep++
			m.customError = ""
			m.textinput.SetValue("")
			m.textinput.Placeholder = "25"
			return m, nil
		case 1:
			if _, err := strconv.Atoi(value); err != nil {
				m.customError = "Work time must be a whole number of minutes."
				return m, nil
			}

			m.customWork = value
			m.customStep++
			m.customError = ""
			m.textinput.SetValue("")
			m.textinput.Placeholder = "5"
			return m, nil
		case 2:
			workMinutes, err := strconv.Atoi(m.customWork)
			if err != nil {
				m.customStep = 1
				m.customWork = ""
				m.customError = "Work time must be a whole number of minutes."
				m.textinput.SetValue("")
				m.textinput.Placeholder = "25"
				return m, nil
			}

			breakMinutes, err := strconv.Atoi(value)
			if err != nil {
				m.customError = "Break time must be a whole number of minutes."
				return m, nil
			}

			m.customBreak = value
			m.timer = timer.New(time.Duration(workMinutes)*time.Minute, time.Duration(breakMinutes)*time.Minute)
			m.screen = TimerRunning
			m.customError = ""
			return m, scheduleNextTick()
		}
	}

	var cmd tea.Cmd
	m.textinput, cmd = m.textinput.Update(msg)
	return m, cmd
}

func (m model) handleTimerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case " ":
		m.timer.Running = !m.timer.Running

		// NOTE: MIGHT ADD OTHER FUNCTIONALITY WHILE THE TIMER IS RUNNING
	}
	return m, nil
}

// initial state of the point of the app
func (m model) Init() tea.Cmd {
	return nil
}

// View - UI screen that gets shown to the user
func (m model) View() string {
	var content string
	switch m.screen {
	case PresetSelect:
		content = m.presetView() + "\n" + mutedStyle.Render("↑/↓ move • enter start • q / quit") + "\n"
	case CustomPresetInput:
		content = m.customTimerView()
	case TimerRunning:
		content = m.timerView() + "\n" + mutedStyle.Render("space pause/resume • q / quit ") + "\n"
	default:
		return ""
	}

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}

// update - handles what happens when the key presses happens
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.progress.Width = max(5, min(msg.Width-5, 50))
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	case tickMsg:
		return m.handleTick()

	default:
		return m, nil
	}
}

func main() {
	// setting up the text input
	ti := textinput.New()
	ti.Focus()
	ti.Placeholder = "Enter value"

	m := model{
		screen:        PresetSelect,
		selectedIndex: 0,
		progress:      progress.New(progress.WithSolidFill("#556b2f"), progress.WithoutPercentage()),
		textinput:     ti,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("error running app: %v\n", err)
	}
}
