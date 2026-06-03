package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// page tracks which screen we're on
type page int

const (
	pageBoot page = iota
	pageHome
)

// App is the root model
type App struct {
	current page
	boot    bootModel
	home    homeModel
	width   int
	height  int
}

func NewApp() App {
	return App{
		current: pageBoot,
		boot:    newBoot(),
	}
}

func (a App) Init() tea.Cmd {
	return a.boot.Init()
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.Type == tea.KeyCtrlC {
			return a, tea.Quit
		}

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height

	case BootCompleteMsg:
		a.current = pageHome
		a.home = newHome(a.width, a.height)
		return a, a.home.Init()
	}

	// delegate to the active model
	switch a.current {
	case pageBoot:
		next, cmd := a.boot.Update(msg)
		a.boot = next.(bootModel)
		return a, cmd
	case pageHome:
		next, cmd := a.home.Update(msg)
		a.home = next.(homeModel)
		return a, cmd
	}

	return a, nil
}

func (a App) View() string {
	switch a.current {
	case pageBoot:
		return a.boot.View()
	case pageHome:
		return a.home.View()
	}
	return ""
}
