package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type CardType string

const (
	Visa       CardType = "Visa"
	MasterCard CardType = "MasterCard"
	Amex       CardType = "American Express"
	Discover   CardType = "Discover"
	Unknown    CardType = "Unknown"
)

type Model struct {
	textInput  textinput.Model
	validation string
	cardType   CardType
	isValid    bool
	quitting   bool
}

func initialModel() Model {
	input := textinput.New()
	input.Placeholder = "Enter credit card number..."
	input.Focus()
	input.CharLimit = 19
	input.Width = 30

	m := Model{
		textInput:  input,
		validation: "",
		cardType:   Unknown,
		isValid:    false,
	}
	return m
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter, tea.KeyCtrlC, tea.KeyEsc:
			m.quitting = true
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
	}

	m.textInput, cmd = m.textInput.Update(msg)


	num := strings.ReplaceAll(m.textInput.Value(), " ", "")
	if len(num) > 0 {
		m.cardType = detectCardType(num)
		valid := validateLuhn(num)
		m.isValid = valid
		if valid {
			m.validation = "✓ Valid credit card number"
		} else {
			m.validation = "✗ Invalid credit card number"
		}
	} else {
		m.validation = ""
		m.cardType = Unknown
		m.isValid = false
	}

	return m, cmd
}

func (m Model) View() string {
	if m.quitting {
		return "Thanks for using Credit Card Validator!\n"
	}


	title := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7D56F4")).
		Bold(true).
		Padding(1, 0)

	greenStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575")).Bold(true)
	redStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B")).Bold(true)

	cardStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFB347")).
		Italic(true)


	var s strings.Builder
	s.WriteString(title.Render("Credit Card Validator"))
	s.WriteString("\n\n")
	s.WriteString(m.textInput.View())
	s.WriteString("\n\n")

	if m.cardType != Unknown {
		s.WriteString(cardStyle.Render(fmt.Sprintf("Card Type: %s", m.cardType)))
		s.WriteString("\n")
	}

	if m.validation != "" {
		if m.isValid {
			s.WriteString(greenStyle.Render(m.validation))
		} else {
			s.WriteString(redStyle.Render(m.validation))
		}
		s.WriteString("\n")
	}

	s.WriteString("\nPress Enter or Esc to quit")

	return s.String()
}

func validateLuhn(number string) bool {
	re := regexp.MustCompile(`\D`)
	number = re.ReplaceAllString(number, "")

	if len(number) < 13 || len(number) > 19 {
		return false
	}

	var digits []int
	for _, char := range number {
		d, err := strconv.Atoi(string(char))
		if err != nil {
			return false
		}
		digits = append(digits, d)
	}

	total := 0
	doubleNext := false
	for i := len(digits) - 1; i >= 0; i-- {
		val := digits[i]
		if doubleNext {
			val *= 2
			if val > 9 {
				val = val/10 + val%10
			}
		}
		total += val
		doubleNext = !doubleNext
	}
	return total%10 == 0
}

func detectCardType(num string) CardType {
	re := regexp.MustCompile(`\D`)
	cleanNum := re.ReplaceAllString(num, "")

	if len(cleanNum) < 4 {
		return Unknown
	}

	first := cleanNum[0]
	first2 := cleanNum[:2]
	first3 := ""
	first4 := ""

	if len(cleanNum) >= 3 {
		first3 = cleanNum[:3]
	}
	if len(cleanNum) >= 4 {
		first4 = cleanNum[:4]
	}

	if first == '4' {
		return Visa
	}

	if (first2 >= "51" && first2 <= "55") || (first4 >= "2221" && first4 <= "2720") {
		return MasterCard
	}

	if first2 == "34" || first2 == "37" {
		return Amex
	}

	if first4 == "6011" || first2 == "65" {
		return Discover
	}
	if first3 >= "644" && first3 <= "649" {
		return Discover
	}
	if len(cleanNum) >= 6 {
		first6 := cleanNum[:6]
		if first6 >= "622126" && first6 <= "622925" {
			return Discover
		}
	}

	return Unknown
}

func main() {
	program := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Printf("Error running program: %v", err)
	}
}