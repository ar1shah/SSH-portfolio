package tui

import (
	"math/rand"
	"strings"
	"time"

	"github.com/ar1shah/ssh-portfolio/assets"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)


const (
	title = "CS Student · Builder"
	bio   = "placeholder lol" +
		"placeholder lol" +
		"placeholder lel"

	contactEmail  = "ari@ar13.dev"
	contactGitHub = "github.com/ar1shah"

	glitchFrames    = 12
	glitchInterval  = 75 * time.Millisecond
	glitchIntensity = 0.38 // max chance a non-space char gets swapped
)

var (
	glitchSymbols = []rune{'@', '#', '$'}
	glitchColors  = []lipgloss.Color{"10", "2", "46", "82", "196", "51", "201"}
)

// styles 

var (
	styleHomeBanner = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	styleTitle   = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).MarginBottom(1)
	styleBio     = lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Width(48)
	styleContact = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleLabel   = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true)
	stylePortrait = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("238")).
			Padding(0, 1).
			MarginRight(4)
	styleHint = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).MarginTop(2)
)

type homeModel struct {
	width       int
	height      int
	glitchFrame int
	glitchDone  bool
}

func newHome(w, h int) homeModel {
	return homeModel{width: w, height: h}
}

func (m homeModel) Init() tea.Cmd {
	return tick(glitchInterval)
}

func (m homeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tickMsg:
		if m.glitchDone {
			return m, nil
		}
		m.glitchFrame++
		if m.glitchFrame >= glitchFrames {
			m.glitchDone = true
			return m, nil
		}
		return m, tick(glitchInterval)
	}
	return m, nil
}

// glitchLines swaps random non-space runes with symbols; intensity fades toward zero.
func glitchLines(lines []string, intensity float64) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		runes := []rune(line)
		for j, r := range runes {
			if r == ' ' || rand.Float64() >= intensity {
				continue
			}
			runes[j] = glitchSymbols[rand.Intn(len(glitchSymbols))]
		}
		out[i] = string(runes)
	}
	return out
}

func (m homeModel) center(text string) string {
	if m.width <= 0 {
		return text
	}
	return lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(text)
}

func (m homeModel) renderBanner() string {
	if m.glitchDone {
		return styleHomeBanner.Render(strings.Join(assets.HomeBanner, "\n"))
	}

	progress := float64(m.glitchFrame) / float64(glitchFrames)
	intensity := glitchIntensity * (1 - progress)
	lines := glitchLines(assets.HomeBanner, intensity)

	color := glitchColors[m.glitchFrame%len(glitchColors)]
	style := lipgloss.NewStyle().Foreground(color).Bold(true)
	return style.Render(strings.Join(lines, "\n"))
}

func (m homeModel) View() string {
	// Banner sits above the two-column block. JoinHorizontal shifts each row by
	// the portrait width on that row, which breaks multi-line ASCII art.
	banner := m.center(m.renderBanner())

	portrait := stylePortrait.Render(assets.Portrait)

	var details strings.Builder
	details.WriteString(styleTitle.Render(title) + "\n\n")
	details.WriteString(styleBio.Render(bio) + "\n\n")
	details.WriteString(styleLabel.Render("[email]  ") + styleContact.Render(contactEmail) + "\n")
	details.WriteString(styleLabel.Render("[github] ") + styleContact.Render(contactGitHub) + "\n")

	body := lipgloss.JoinHorizontal(lipgloss.Top, portrait, details.String())
	hint := styleHint.Render("q quit")

	return "\n\n" + banner + "\n\n" + body + "\n" + hint
}
