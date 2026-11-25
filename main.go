package main

import (
	"fmt"
	"os"
	"log"
	"strconv"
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

type model struct {
	list list.Model 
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
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd 
	m.list, cmd = m.list.Update(msg)
	return m, cmd 
}

func (m model) View() tea.View {
	v := tea.NewView(docStyle.Render(m.list.View()))
	v.AltScreen = true
	return v
}

func main() {
	db, err := _db.Open()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	chapters, err := _db.GetChapters(db)
	if err != nil {
		log.Fatal(err)
	}

	var items []list.Item 
	for key, val := range chapters {
		items = append(items, item{	
			title: strconv.Itoa(key),
			desc: val,
		})
	}
	
	m := model{list: list.New(items, list.NewDefaultDelegate(), 0, 0)}
	m.list.Title = "Bible Chapters"

	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}

}

