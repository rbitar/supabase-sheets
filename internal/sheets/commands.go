package sheets

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
)

func (m *model) startCommandPrompt() tea.Cmd {
	m.clearNormalPrefixes()
	m.mode = commandMode
	m.promptKind = commandPrompt
	m.commandPending = true
	m.commandBuffer = ""
	m.commandCursor = 0
	return tea.Batch(
		m.editCursor.Focus(),
		m.editCursor.SetMode(cursor.CursorBlink),
	)
}

func (m *model) clearCommandPrompt() {
	m.mode = normalMode
	m.promptKind = noPrompt
	m.commandPending = false
	m.commandBuffer = ""
	m.commandCursor = 0
	m.editCursor.Blur()
}

func (m *model) handlePendingCommand(msg tea.KeyMsg) (tea.Cmd, bool) {
	if isEscapeKey(msg) {
		m.clearCommandPrompt()
		return nil, true
	}

	switch msg.Type {
	case tea.KeyEnter:
		return m.executePrompt(), true
	case tea.KeyLeft, tea.KeyCtrlB:
		moveTextInputCursor(m.commandBuffer, &m.commandCursor, -1)
		return m.restartCursorBlink(), true
	case tea.KeyRight, tea.KeyCtrlF:
		moveTextInputCursor(m.commandBuffer, &m.commandCursor, 1)
		return m.restartCursorBlink(), true
	case tea.KeyHome, tea.KeyCtrlA:
		m.commandCursor = 0
		return m.restartCursorBlink(), true
	case tea.KeyEnd, tea.KeyCtrlE:
		m.commandCursor = len(normalizedTextInputValue(m.commandBuffer))
		return m.restartCursorBlink(), true
	case tea.KeyBackspace:
		if m.commandBuffer == "" {
			m.clearCommandPrompt()
			return nil, true
		}
		deleteTextInputBeforeCursor(&m.commandBuffer, &m.commandCursor)
		return m.restartCursorBlink(), true
	case tea.KeyDelete, tea.KeyCtrlD:
		deleteTextInputAtCursor(&m.commandBuffer, &m.commandCursor)
		return m.restartCursorBlink(), true
	case tea.KeySpace:
		insertRunesAtTextInputCursor(&m.commandBuffer, &m.commandCursor, []rune{' '})
		return m.restartCursorBlink(), true
	case tea.KeyCtrlK:
		deleteTextInputToEndOfCursor(&m.commandBuffer, &m.commandCursor)
		return m.restartCursorBlink(), true
	case tea.KeyCtrlU:
		deleteTextInputToStartOfCursor(&m.commandBuffer, &m.commandCursor)
		return m.restartCursorBlink(), true
	case tea.KeyCtrlW:
		deleteTextInputWordBeforeCursor(&m.commandBuffer, &m.commandCursor)
		return m.restartCursorBlink(), true
	case tea.KeyRunes:
		if len(msg.Runes) == 0 {
			return m.restartCursorBlink(), true
		}
		insertRunesAtTextInputCursor(&m.commandBuffer, &m.commandCursor, msg.Runes)
		return m.restartCursorBlink(), true
	}

	switch msg.String() {
	case "ctrl+h":
		if m.commandCursor == 0 && m.commandBuffer == "" {
			m.clearCommandPrompt()
			return nil, true
		}
		deleteTextInputBeforeCursor(&m.commandBuffer, &m.commandCursor)
		return m.restartCursorBlink(), true
	default:
		return nil, true
	}
}

func (m *model) executePrompt() tea.Cmd {
	command := strings.TrimSpace(m.commandBuffer)
	promptKind := m.promptKind
	m.clearCommandPrompt()
	if promptKind == searchForwardPrompt || promptKind == searchBackwardPrompt {
		return m.executeSearchPrompt(command, promptKind)
	}
	if command == "" {
		return nil
	}

	name, arg := splitCommandArgument(command)
	switch {
	case strings.EqualFold(command, "q"),
		strings.EqualFold(command, "q!"),
		strings.EqualFold(command, "quit"),
		strings.EqualFold(command, "quit!"),
		strings.EqualFold(command, "exit"),
		strings.EqualFold(command, "exit!"):
		return tea.Quit
	case strings.EqualFold(command, "wq"),
		strings.EqualFold(command, "x"):
		if m.supabase != nil {
			if err := m.saveToSupabaseSync(); err != nil {
				m.commandMessage = err.Error()
				m.commandError = true
				return nil
			}
		}
		return tea.Quit
	case strings.EqualFold(command, "help"),
		strings.EqualFold(command, "?"):
		m.commandMessage = "Commands: q, w, wq, tables, goto <cell>, <cell>"
		m.commandError = false
		return nil
	case strings.EqualFold(command, "tables"):
		if m.supabase != nil {
			m.mode = tablePickerMode
			m.tablePickerIdx = 0
		}
		return nil
	}

	if ref, ok := parseCellRef(command); ok {
		m.recordJumpFromCurrent()
		m.goToCell(ref.row, ref.col)
		return nil
	}

	if strings.EqualFold(name, "goto") || strings.EqualFold(name, "go") {
		ref, ok := parseCellRef(arg)
		if !ok {
			m.commandMessage = fmt.Sprintf("invalid cell: '%s'", arg)
			m.commandError = true
			return nil
		}
		m.recordJumpFromCurrent()
		m.goToCell(ref.row, ref.col)
		return nil
	}

	if strings.EqualFold(name, "write") || strings.EqualFold(name, "w") {
		if m.supabase != nil {
			if err := m.saveToSupabaseSync(); err != nil {
				m.commandMessage = err.Error()
				m.commandError = true
				return nil
			}
			m.commandMessage = fmt.Sprintf("saved to %s", m.supabase.tableName)
			m.commandError = false
			return nil
		}
		m.commandMessage = "not connected to Supabase"
		m.commandError = true
		return nil
	}

	if strings.EqualFold(name, "reload") || strings.EqualFold(name, "r") {
		if m.supabase != nil && m.supabase.tableName != "" {
			for i, t := range m.supabase.tables {
				if t.name == m.supabase.tableName {
					result, cmd := m.selectTable(i)
					*m = result.(model)
					return cmd
				}
			}
		}
		return nil
	}

	m.commandMessage = fmt.Sprintf("no such command: '%s'", command)
	m.commandError = true
	return nil
}

func splitCommandArgument(input string) (name, arg string) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", ""
	}

	index := strings.IndexFunc(input, unicode.IsSpace)
	if index == -1 {
		return input, ""
	}

	return input[:index], strings.TrimSpace(input[index:])
}

