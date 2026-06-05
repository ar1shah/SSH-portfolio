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
	phaseBlink   bootPhase = iota // blinking cursor before anything appears
	phaseBanner                   // typewriter banner
	phaseSystem                   // fake system lines
	phaseSpinner                  // spinner + "done"
	phaseDone
)

var systemLines = []string{
	"> initializing session...",
	"> loading portfolio data...",
	"> rendering interface...",
}

// timings
const (
	blinkInterval  = 650 * time.Millisecond
	bannerInterval = 140 * time.Millisecond
	sysLineDelay   = 600 * time.Millisecond
	spinnerDur     = 1400 * time.Millisecond
)

// lipgloss styles — green terminal aesthetic
var (
	styleGreen  = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	styleDim    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleBanner = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
)

type bootModel struct {
	phase      bootPhase
	bannerLine int     // how many banner lines have printed
	sysLine    int     // how many system lines have printed
	blinkOn    bool    // cursor blink state
	blinkCount int     // how many blinks before moving on
	spinner    spinner.Model
	spinnerOn  bool
	spinnerEnd time.Time
	done       bool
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
			m.phase = phaseBanner
			return m, tick(bannerInterval)
		}
		return m, tick(blinkInterval)

	case phaseBanner:
		m.bannerLine++
		if m.bannerLine >= len(assets.Banner) {
			m.phase = phaseSystem
			return m, tick(sysLineDelay)
		}
		return m, tick(bannerInterval)

	case phaseSystem:
		m.sysLine++
		if m.sysLine >= len(systemLines) {
			m.phase = phaseSpinner
			m.spinnerEnd = time.Now().Add(spinnerDur)
			return m, tea.Batch(m.spinner.Tick, tick(10*time.Millisecond))
		}
		return m, tick(sysLineDelay)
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

	case phaseBanner, phaseSystem, phaseSpinner, phaseDone:
		// banner lines printed so far
		for i := 0; i < m.bannerLine && i < len(assets.Banner); i++ {
			sb.WriteString(styleBanner.Render("  "+assets.Banner[i]) + "\n")
		}
		sb.WriteString("\n")

		// system lines
		for i := 0; i < m.sysLine && i < len(systemLines); i++ {
			sb.WriteString(styleGreen.Render("  "+systemLines[i]) + "\n")
		}

		if m.phase == phaseSpinner {
			sb.WriteString("\n  " + m.spinner.View() + styleDim.Render(" loading...") + "\n")
		}
		if m.phase == phaseDone {
			sb.WriteString("\n  " + styleGreen.Render("> done.") + "\n")
		}
	}

	sb.WriteString(styleDim.Render("\n\n  press any key to skip"))
	return sb.String()
}
