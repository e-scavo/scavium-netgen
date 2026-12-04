package sqlite

import (
	"errors"
	"fmt"
	"strings"
)

// migrationColumnDefinitionTokens6148 isolates a single top-level CREATE
// TABLE column definition while respecting nested parentheses (DEFAULT and
// CHECK expressions) and quoted SQL tokens. It does NOT parse arbitrary SQL
// semantics; unsupported or malformed CREATE TABLE shapes fail closed.
func migrationColumnDefinitionTokens6148(createSQL, column string) ([]string, error) {
	tokens, err := migrationDDLTokens6132(createSQL)
	if err != nil {
		return nil, err
	}
	if len(tokens) < 5 || tokens[0] != "CREATE" || tokens[1] != "TABLE" {
		return nil, errors.New("unsupported CREATE TABLE statement")
	}
	open := -1
	for i, t := range tokens {
		if t == "(" {
			open = i
			break
		}
	}
	if open < 0 {
		return nil, errors.New("CREATE TABLE column list absent")
	}
	depth, start := 1, open+1
	var result []string
	seen := false
	for i := start; i < len(tokens); i++ {
		switch tokens[i] {
		case "(":
			depth++
		case ")":
			depth--
		}
		if depth < 0 {
			return nil, errors.New("unbalanced CREATE TABLE parentheses")
		}
		if depth != 0 && !(depth == 1 && tokens[i] == ",") {
			continue
		}
		end := i
		if end > start && migrationIdentifierMatches6148(tokens[start], column) {
			if seen {
				return nil, fmt.Errorf("duplicate column declaration %q", column)
			}
			result = tokens[start:end]
			seen = true
		}
		if depth == 0 {
			if !seen {
				return nil, fmt.Errorf("column %q not found in CREATE TABLE DDL", column)
			}
			return result, nil
		}
		start = i + 1
	}
	return nil, errors.New("unterminated CREATE TABLE column list")
}

func migrationIdentifierMatches6148(token, name string) bool {
	if strings.EqualFold(token, name) {
		return true
	}
	if len(token) < 2 {
		return false
	}
	switch token[0] {
	case '"', '`':
		if token[len(token)-1] != token[0] {
			return false
		}
		delim := string(token[0])
		return strings.EqualFold(strings.ReplaceAll(token[1:len(token)-1], delim+delim, delim), name)
	case '[':
		return token[len(token)-1] == ']' && strings.EqualFold(token[1:len(token)-1], name)
	}
	return false
}
