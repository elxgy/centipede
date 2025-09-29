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

var validCommands = map[string]bool{
	CmdSearch: true,
	CmdAsk:    true,
	CmdIndex:  true,
	CmdHelp:   true,
	CmdStatus: true,
	CmdQuit:   true,
	CmdQ:      true,
}

func IsValid(cmdType string) bool {
	return validCommands[cmdType]
}

var allCommandSuggestions = []string{
	"search <query>",
	"ask <question>",
	"index",
	"help",
	"status",
	"quit",
}

func GetSuggestions(partial string) []string {
	if partial == "" {
		return allCommandSuggestions
	}

	partial = strings.ToLower(partial)
	suggestions := make([]string, 0, len(allCommandSuggestions))
	
	for _, cmd := range allCommandSuggestions {
		if strings.HasPrefix(strings.ToLower(cmd), partial) {
			suggestions = append(suggestions, cmd)
		}
	}
	
	return suggestions
}