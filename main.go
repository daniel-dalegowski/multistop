package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type stopwatch struct {
	name      string
	elapsed   time.Duration
	running   bool
	startedAt time.Time
}

func (s *stopwatch) current() time.Duration {
	if s.running {
		return s.elapsed + time.Since(s.startedAt)
	}
	return s.elapsed
}

func (s *stopwatch) toggle() {
	if s.running {
		s.elapsed += time.Since(s.startedAt)
		s.running = false
	} else {
		s.startedAt = time.Now()
		s.running = true
	}
}

func (s *stopwatch) reset() {
	s.running = false
	s.elapsed = 0
}

type mode int

const (
	modeNormal mode = iota
	modeAdding
	modeRenaming
)

type model struct {
	watches  []*stopwatch
	cursor   int
	mode     mode
	input    textinput.Model
	quitting bool

	statePath string
	saveErr   error
	lastSave  time.Time
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func initialModel(statePath string) (model, error) {
	ti := textinput.New()
	ti.CharLimit = 40

	watches, cursor, ok, err := loadState(statePath)
	if err != nil {
		return model{}, err
	}
	if !ok {
		watches = []*stopwatch{{name: "Stopwatch 1"}}
	}

	return model{
		watches:   watches,
		cursor:    cursor,
		mode:      modeNormal,
		input:     ti,
		statePath: statePath,
	}, nil
}

func (m model) Init() tea.Cmd {
	return tickCmd()
}

// Update saves after every key handled in normal mode, which covers every
// change to the stopwatches (and the cursor) but not typing in the text input.
// While any watch is running it also saves once a second, so if the app is
// killed (e.g. its terminal is closed) the watches stop near when that happened.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	m, cmd := m.update(msg)
	switch msg.(type) {
	case tea.KeyMsg:
		if m.mode == modeNormal {
			m.save()
		}
	case tickMsg:
		if m.anyRunning() && time.Since(m.lastSave) >= time.Second {
			m.save()
		}
	}
	return m, cmd
}

func (m *model) save() {
	m.saveErr = saveState(m.statePath, m.watches, m.cursor)
	m.lastSave = time.Now()
}

func (m model) anyRunning() bool {
	for _, w := range m.watches {
		if w.running {
			return true
		}
	}
	return false
}

func (m model) update(msg tea.Msg) (model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		return m, tickCmd()

	case tea.KeyMsg:
		if m.mode == modeAdding || m.mode == modeRenaming {
			switch msg.String() {
			case "enter":
				name := m.input.Value()
				if name == "" {
					name = "Stopwatch"
				}
				if m.mode == modeAdding {
					m.watches = append(m.watches, &stopwatch{name: name})
					m.cursor = len(m.watches) - 1
				} else {
					m.watches[m.cursor].name = name
				}
				m.mode = modeNormal
				m.input.Blur()
				m.input.SetValue("")
				return m, nil
			case "esc":
				m.mode = modeNormal
				m.input.Blur()
				m.input.SetValue("")
				return m, nil
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}

		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.watches)-1 {
				m.cursor++
			}

		case " ":
			if len(m.watches) > 0 {
				m.watches[m.cursor].toggle()
			}

		case "R":
			if len(m.watches) > 0 {
				m.watches[m.cursor].reset()
			}

		case "n":
			m.mode = modeAdding
			m.input.SetValue("")
			m.input.Placeholder = fmt.Sprintf("Stopwatch %d", len(m.watches)+1)
			m.input.Width = 40
			m.input.Focus()
			return m, textinput.Blink

		case "e":
			if len(m.watches) > 0 {
				m.mode = modeRenaming
				// Fit the input (prompt, text and cursor) to the name column;
				// it scrolls horizontally rather than wrapping.
				m.input.Width = maxNameWidth - lipgloss.Width(m.input.Prompt) - 1
				m.input.SetValue(m.watches[m.cursor].name)
				m.input.Focus()
				return m, textinput.Blink
			}

		case "d":
			if len(m.watches) > 0 {
				m.watches = append(m.watches[:m.cursor], m.watches[m.cursor+1:]...)
				if m.cursor >= len(m.watches) && m.cursor > 0 {
					m.cursor--
				}
			}
		}
	}
	return m, nil
}

var (
	greenDot   = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render("●")
	redDot     = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render("●")
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
	nameStyle   = lipgloss.NewStyle().Bold(true)
	timeStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	helpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).MarginTop(1)
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("13")).MarginBottom(1)
)

// maxNameWidth is the widest the name column grows before names word-wrap.
const maxNameWidth = 30

// nameWidth sizes the name column to fit the longest name, up to maxNameWidth.
// While renaming it is always maxNameWidth, to give the input room.
func (m model) nameWidth() int {
	if m.mode == modeRenaming {
		return maxNameWidth
	}
	w := 1
	for _, sw := range m.watches {
		w = max(w, lipgloss.Width(sw.name))
	}
	return min(w, maxNameWidth)
}

func formatDuration(d time.Duration) string {
	h := int(d / time.Hour)
	m := int((d % time.Hour) / time.Minute)
	s := int((d % time.Minute) / time.Second)
	cs := int((d % time.Second) / (10 * time.Millisecond))
	return fmt.Sprintf("%02d:%02d:%02d.%02d", h, m, s, cs)
}

func (m model) View() string {
	if m.quitting {
		return ""
	}

	s := titleStyle.Render("Multi-Stopwatch") + "\n"

	nameW := m.nameWidth()
	for i, w := range m.watches {
		dot := redDot
		if w.running {
			dot = greenDot
		}

		cursor := "  "
		if i == m.cursor {
			cursor = cursorStyle.Render("> ")
		}

		var name string
		if m.mode == modeRenaming && i == m.cursor {
			name = lipgloss.NewStyle().Width(nameW).Render(m.input.View())
		} else {
			name = nameStyle.Width(nameW).Render(w.name)
		}

		// Joining as blocks keeps the dot and time on the first line of a
		// wrapped name.
		s += lipgloss.JoinHorizontal(lipgloss.Top,
			cursor+dot+" ", name, "  "+timeStyle.Render(formatDuration(w.current()))) + "\n"
	}

	if m.mode == modeAdding {
		s += "\n" + dimStyle.Render("new stopwatch name: ") + m.input.View()
	}

	if m.saveErr != nil {
		s += "\n" + errStyle.Render("could not save: "+m.saveErr.Error())
	}

	s += helpStyle.Render("\nspace start/pause  R reset  n new  e rename  d delete  ↑/↓ select  q quit")

	return s
}

func main() {
	defaultPath, err := defaultStatePath()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	statePath := flag.String("state", defaultPath, "file to save stopwatches in")
	flag.Parse()

	m, err := initialModel(*statePath)
	if err != nil {
		// Don't start (and later overwrite) over a state file we couldn't read.
		fmt.Printf("error: loading %s: %v\n", *statePath, err)
		os.Exit(1)
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	// Record the exact stop time, including when interrupted by a signal.
	if fm, ok := final.(model); ok {
		fm.save()
	}
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
