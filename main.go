package main

import (
	"fmt"
	"os"
	"log"
	_db "github.com/keganXi/canon/internal/db"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/bubbles/viewport"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)


var docStyle = lipgloss.NewStyle().Margin(1, 2)

type item struct {
	title, desc string 
}

func (i item) Title() string { return i.title }

func (i item) Description() string { return i.desc }

func (i item) FilterValue() string { return i.title }

type model struct {
	list list.Model 
	height int 
	width int
	book _db.Book 
	viewport viewport.Model
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			selectedItem := m.list.SelectedItem()
			chapter, ok := selectedItem.(item)
			if !ok {
				return m, nil 
			}
			app := &_db.DBConfig{}
			app.Init()
			db := app.GetDB()
			defer db.Close()
			books, err := app.GetBook(chapter.title)
			if err != nil {
				return m, nil
			}
			m.book = books
		}
	case tea.WindowSizeMsg:
		h, _ := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-5)
		m.height = msg.Height
		m.width = msg.Width
	}

	var cmd tea.Cmd 
	m.list, cmd = m.list.Update(msg)
	return m, cmd 
}

func (m model) View() tea.View {
	sidebar := docStyle.Width(33).Height(m.height).Render(m.list.View())
	var bookString string
	for _, v := range m.book.Content {
		bookString = bookString + "\n" + v.Verse + ".\t" + v.Text
	}

	body := docStyle.Width(m.width-44).Height(m.height-2).SetString(m.book.Book + "\n\n" + bookString).Render(m.viewport.View())
	layout := lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebar,
		body,
	)
	view := tea.NewView(layout)
	view.AltScreen = true
	view.WindowTitle = "Canon"
	return view
}

func main() {
	app := &_db.DBConfig{}
	app.Init()
	db := app.GetDB()
	defer db.Close()

	books, err := app.AllBooks()
	if err != nil {
		log.Fatal(err)
	}

	var items []list.Item 
	for key, val := range books {
		items = append(items, item{	
			title: key,
			desc: val[:25] + "...",
		})
	}
	
	m := model{list: list.New(items, list.NewDefaultDelegate(), 0, 0)}
	
	m.list.Title = "Bible Books"

	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}

}

