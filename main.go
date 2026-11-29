package main

import (
	"fmt"
	"os"
	"log"
	_db "github.com/keganXi/canon/internal/db"
	"charm.land/lipgloss/v2"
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


// track state
type model struct {
	list list.Model 
	height int 
	width int
	bookSelected string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		h, _ := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-5)
		m.height = msg.Height
		m.width = msg.Width
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			selectedItem := m.list.SelectedItem()
			chapter, ok := selectedItem.(item)
			if !ok {
				return m, nil 
			}
			m.bookSelected = chapter.title
		}
	}

	var cmd tea.Cmd 
	m.list, cmd = m.list.Update(msg)
	return m, cmd 
}

func (m model) View() tea.View {
	sidebar := docStyle.Width(33).Height(m.height).Render(m.list.View())
	body := docStyle.Width(m.width-44).Height(m.height-2).Render("Exodus 1\n\nThese are the names...")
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
	db, err := _db.Open()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	books, err := _db.AllBooks(db)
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

