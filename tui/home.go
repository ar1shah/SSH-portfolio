package tui

import (
	"strings"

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
	width  int
	height int
}

func newHome(w, h int) homeModel {
	return homeModel{width: w, height: h}
}

func (m homeModel) Init() tea.Cmd { return nil }

func (m homeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m homeModel) View() string {
	// Banner sits above the two-column block. JoinHorizontal shifts each row by
	// the portrait width on that row, which breaks multi-line ASCII art.
	banner := styleHomeBanner.Render(strings.Join(assets.HomeBanner, "\n"))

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
