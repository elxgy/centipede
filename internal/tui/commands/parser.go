package commands

import (
	"strings"
	"unicode"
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
)

func Parse(input string) *Command {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}

	parts := parseArgs(input)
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

func parseArgs(s string) []string {
	var args []string
	var current strings.Builder
	inQuote := false
	quoteChar := rune(0)

	for _, r := range s {
		switch {
		case r == '"' || r == '\'':
			if !inQuote {
				inQuote = true
				quoteChar = r
			} else if r == quoteChar {
				inQuote = false
				if current.Len() > 0 {
					args = append(args, current.String())
					current.Reset()
				}
			} else {
				current.WriteRune(r)
			}
		case inQuote:
			current.WriteRune(r)
		case unicode.IsSpace(r):
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}

	if current.Len() > 0 {
		args = append(args, current.String())
	}

	return args
}

var validCommands = map[string]bool{
	CmdSearch: true,
	CmdAsk:    true,
	CmdIndex:  true,
	CmdHelp:   true,
}

func IsValid(cmdType string) bool {
	return validCommands[cmdType]
}
