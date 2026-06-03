package tui

import (
	"strings"

	"github.com/ar1shah/ssh-portfolio/assets"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)


const (
	name  = "Ari Shah"
	title = "CS Student · Builder"
	bio   = "placeholder lol" +
		"placeholder lol" +
		"placeholder lel"

	contactEmail  = "ari@ar13.dev"
	contactGitHub = "github.com/ar1shah"
)

// styles 

var (
	styleName    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10")).MarginBottom(1)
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
	portrait := stylePortrait.Render(assets.Portrait)

	var info strings.Builder
	info.WriteString(styleName.Render(name) + "\n")
	info.WriteString(styleTitle.Render(title) + "\n\n")
	info.WriteString(styleBio.Render(bio) + "\n\n")
	info.WriteString(styleLabel.Render("[email]  ") + styleContact.Render(contactEmail) + "\n")
	info.WriteString(styleLabel.Render("[github] ") + styleContact.Render(contactGitHub) + "\n")

	layout := lipgloss.JoinHorizontal(lipgloss.Top, portrait, info.String())

	hint := styleHint.Render("q quit")

	return "\n\n" + layout + "\n" + hint
}
