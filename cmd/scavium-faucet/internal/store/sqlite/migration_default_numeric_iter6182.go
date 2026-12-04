package sqlite

import (
	"database/sql"
	"errors"
	"regexp"
	"strings"
)

// A narrow numeric-literal grammar for the column-repair compatibility gate.
// This does not evaluate arbitrary DEFAULT expressions: arithmetic, function
// calls, collations, and parenthesized expressions are deliberately rejected.
var migrationNumberLiteral6182 = regexp.MustCompile(`^[+-]?(?:0X[0-9A-F]+|(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:E[+-]?[0-9]+)?)$`)

func migrationDefaultLiteral6182(tokens []string, at int) (sql.NullString, int, error) {
	if at >= len(tokens) {
		return sql.NullString{}, at, errors.New("missing DEFAULT expression")
	}
	first := tokens[at]
	if strings.HasPrefix(first, "'") || strings.HasPrefix(first, `"`) {
		// Quoted SQL tokens (including escaped quotes and spaces) are already
		// delimited by migrationDDLTokens6132. Preserve their exact representation.
		return sql.NullString{String: first, Valid: true}, at + 1, nil
	}
	switch first {
	case "NULL", "TRUE", "FALSE":
		return sql.NullString{String: first, Valid: true}, at + 1, nil
	}
	end := at
	for end < len(tokens) {
		switch tokens[end] {
		case "NOT", "CHECK", "DEFAULT":
			goto done
		}
		end++
	}
done:
	candidate := strings.Join(tokens[at:end], "")
	if !migrationNumberLiteral6182.MatchString(candidate) {
		return sql.NullString{}, at, errors.New("unsupported DEFAULT expression")
	}
	return sql.NullString{String: candidate, Valid: true}, end, nil
}

func migrationDefaultsMatch6182(expected, actual sql.NullString) bool {
	if expected.Valid != actual.Valid {
		return false
	}
	if !expected.Valid {
		return true
	}
	// Only unquoted numeric/SQLite-constant keywords have case-insensitive
	// spellings. Quoted strings must be compared byte-for-byte, not folded.
	if strings.HasPrefix(expected.String, "'") || strings.HasPrefix(expected.String, `"`) {
		return expected.String == actual.String
	}
	return strings.EqualFold(expected.String, actual.String)
}
