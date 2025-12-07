package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mikheilgorgadze/ssh-chess/internal/chess"
)

const DefaultWidth = 20
const ListHeight = 14

var (
	titleStyle        = lipgloss.NewStyle().MarginLeft(2)
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	paginationStyle   = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
	helpStyle         = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
	quitTextStyle     = lipgloss.NewStyle().Margin(1, 0, 2, 4)
)

type item string

func (i item) FilterValue() string {return ""}

type itemDelegate struct{}

func (d itemDelegate) Height() int                             { return 1 }
func (d itemDelegate) Spacing() int                            { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(item)
	if !ok {
		return
	}

	str := fmt.Sprintf("%d. %s", index+1, i)

	fn := itemStyle.Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return selectedItemStyle.Render("> " + strings.Join(s, " "))
		}
	}

	fmt.Fprint(w, fn(str))
}


type Model struct {
	list list.Model
	activeApp tea.Model
	width int
	height int
}

func NewApp() *Model {
	items := []list.Item{
		item("chess"),
		item("snake"),
	}
	l := list.New(items, itemDelegate{}, DefaultWidth, ListHeight)
	l.Title = "Choose game"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = titleStyle
	l.Styles.PaginationStyle = paginationStyle
	l.Styles.HelpStyle = helpStyle
	return &Model{
		list: l,
	}
}

//TODO make this Update method more robust
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()
		if m.activeApp != nil {
			if key == "esc" {
				m.activeApp = nil
				return m, nil
			}
		}
		switch key {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			i, ok := m.list.SelectedItem().(item)
			if ok {
				choice := string(i)
				switch choice {
				case "chess":
					m.activeApp = chess.NewGame()
					return m, func() tea.Msg {
						return tea.WindowSizeMsg{Width: m.width, Height: m.height}
					}
				}
			}
			return m, nil
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.activeApp != nil {
			m.activeApp, cmd = m.activeApp.Update(msg)
		}
	case tea.MouseMsg:
		if m.activeApp != nil {
			m.activeApp, cmd = m.activeApp.Update(msg)
		}
	}
	m.list, cmd = m.list.Update(msg)
	return m, cmd 
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) View() string {
	if m.activeApp != nil {
		return m.activeApp.View()
	} else {
		return m.list.View()
	}
}
