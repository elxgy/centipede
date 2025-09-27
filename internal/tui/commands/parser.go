package commands

import (
	"strings"
)

type Command struct {
	Type string
	Args []string
	Raw  string
}

const (
	CmdSearch = "search"
	CmdAsk    = "ask"
	CmdIndex  = "index"
	CmdHelp   = "help"
	CmdStatus = "status"
	CmdQuit   = "quit"
	CmdQ      = "q"
)

func Parse(input string) *Command {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}

	parts := strings.Fields(input)
	if len(parts) == 0 {
		return nil
	}

	cmdType := strings.ToLower(parts[0])
	args := []string{}
	
	if len(parts) > 1 {
		args = parts[1:]
	}

	return &Command{
		Type: cmdType,
		Args: args,
		Raw:  input,
	}
}

func IsValid(cmdType string) bool {
	validCommands := []string{
		CmdSearch, CmdAsk, CmdIndex, CmdHelp, CmdStatus, CmdQuit, CmdQ,
	}

	for _, valid := range validCommands {
		if cmdType == valid {
			return true
		}
	}
	return false
}

func GetSuggestions(partial string) []string {
	allCommands := []string{
		"search <query>",
		"ask <question>",
		"index",
		"help",
		"status",
		"quit",
	}

	if partial == "" {
		return allCommands
	}

	var suggestions []string
	partial = strings.ToLower(partial)
	
	for _, cmd := range allCommands {
		if strings.HasPrefix(strings.ToLower(cmd), partial) {
			suggestions = append(suggestions, cmd)
		}
	}
	
	return suggestions
}