package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/ar1shah/ssh-portfolio/assets"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// BootCompleteMsg is sent when the boot animation finishes.
type BootCompleteMsg struct{}

// boot phases — each phase drives what gets rendered and how long it lasts
type bootPhase int

const (
	phaseBlink       bootPhase = iota // blinking cursor before anything appears
	phaseSystem                       // typewriter system log lines
	phaseBannerFlash                  // flash ASCII name banner
	phaseSpinner                      // spinner + "done"
	phaseDone
)

var systemLines = []string{
	"> initializing session...",
	"> loading portfolio data...",
	"> rendering interface...",
}

// timings
const (
	blinkInterval      = 650 * time.Millisecond
	typewriterInterval = 45 * time.Millisecond
	sysLinePause       = 220 * time.Millisecond
	flashInterval      = 120 * time.Millisecond
	flashToggles       = 6 // on/off cycles before banner stays visible
	spinnerDur         = 1400 * time.Millisecond
)

// lipgloss styles — green terminal aesthetic
var (
	styleGreen  = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	styleDim    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleBanner = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
)

type bootModel struct {
	phase            bootPhase
	sysLine          int  // current system log line being typed
	sysChar          int  // chars revealed on the current line
	bannerVisible    bool // toggled during banner flash
	bannerFlashCount int
	blinkOn          bool // cursor blink state
	blinkCount       int  // how many blinks before moving on
	spinner          spinner.Model
	spinnerEnd       time.Time
	done             bool
}

func newBoot() bootModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = styleGreen
	return bootModel{
		phase:   phaseBlink,
		blinkOn: true,
		spinner: s,
	}
}

type tickMsg struct{}

func tick(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(_ time.Time) tea.Msg { return tickMsg{} })
}

func (m bootModel) Init() tea.Cmd {
	return tick(blinkInterval)
}

func (m bootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// skip boot on any key press
		if !m.done {
			m.done = true
			return m, func() tea.Msg { return BootCompleteMsg{} }
		}

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		if time.Now().After(m.spinnerEnd) {
			m.phase = phaseDone
			m.done = true
			return m, func() tea.Msg { return BootCompleteMsg{} }
		}
		return m, cmd

	case tickMsg:
		return m.handleTick()
	}
	return m, nil
}

func (m bootModel) handleTick() (bootModel, tea.Cmd) {
	switch m.phase {
	case phaseBlink:
		m.blinkOn = !m.blinkOn
		m.blinkCount++
		if m.blinkCount >= 5 {
			m.phase = phaseSystem
			return m, tick(typewriterInterval)
		}
		return m, tick(blinkInterval)

	case phaseSystem:
		line := systemLines[m.sysLine]
		if m.sysChar < len(line) {
			m.sysChar++
			return m, tick(typewriterInterval)
		}
		if m.sysLine < len(systemLines)-1 {
			m.sysLine++
			m.sysChar = 0
			return m, tick(sysLinePause)
		}
		m.sysLine = len(systemLines) // mark all log lines complete for rendering
		m.phase = phaseBannerFlash
		m.bannerVisible = true
		return m, tick(flashInterval)

	case phaseBannerFlash:
		m.bannerVisible = !m.bannerVisible
		m.bannerFlashCount++
		if m.bannerFlashCount >= flashToggles {
			m.bannerVisible = true
			m.phase = phaseSpinner
			m.spinnerEnd = time.Now().Add(spinnerDur)
			return m, tea.Batch(m.spinner.Tick, tick(10*time.Millisecond))
		}
		return m, tick(flashInterval)
	}
	return m, nil
}

func (m bootModel) View() string {
	var sb strings.Builder

	// some top padding
	sb.WriteString("\n\n")

	switch m.phase {
	case phaseBlink:
		cursor := " "
		if m.blinkOn {
			cursor = styleGreen.Render("█")
		}
		sb.WriteString(fmt.Sprintf("  %s\n", cursor))

	default:
		// completed system log lines
		for i := 0; i < m.sysLine && i < len(systemLines); i++ {
			sb.WriteString(styleGreen.Render("  "+systemLines[i]) + "\n")
		}

		// current line still typing
		if m.phase == phaseSystem && m.sysLine < len(systemLines) {
			line := systemLines[m.sysLine]
			typed := line[:m.sysChar]
			cursor := styleGreen.Render("█")
			sb.WriteString(styleGreen.Render("  "+typed) + cursor + "\n")
		}

		// banner flashes in after the log finishes
		if m.phase >= phaseBannerFlash && m.bannerVisible {
			sb.WriteString("\n")
			for _, line := range assets.Banner {
				sb.WriteString(styleBanner.Render("  "+line) + "\n")
			}
		}

		if m.phase == phaseSpinner {
			sb.WriteString("\n  " + m.spinner.View() + styleDim.Render(" loading...") + "\n")
		}
		if m.phase == phaseDone {
			sb.WriteString("\n  " + styleGreen.Render("> done.") + "\n")
		}
	}

	return sb.String()
}
