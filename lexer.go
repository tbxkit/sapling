package sapling

import (
	"fmt"
	"strings"
)

const (
	delimVarStart     = "{{"
	delimVarEnd       = "}}"
	delimBlockStart   = "{%"
	delimBlockEnd     = "%}"
	delimCommentStart = "{#"
	delimCommentEnd   = "#}"
)

// twoCharOperators must be checked before single-char operators.
var twoCharOperators = []string{"==", "!=", "<=", ">=", "**", "//", "..", "??", "?:"}

const singleCharOperators = "+-*~<>=?"
const punctuationChars = ".,()[]{}|:"

// lex tokenizes template source into a flat list of tokens. name is used
// only to annotate error messages.
func lex(name, src string) ([]token, error) {
	l := &lexer{name: name, src: src, line: 1, toks: make([]token, 0, 64)}
	if err := l.run(); err != nil {
		return nil, err
	}
	return l.toks, nil
}

type lexer struct {
	name string
	src  string
	pos  int
	line int
	toks []token

	trimNextTextLeft bool
}

func (l *lexer) run() error {
	for l.pos < len(l.src) {
		rest := l.src[l.pos:]
		if strings.HasPrefix(rest, delimCommentStart) {
			if err := l.lexComment(); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(rest, delimVarStart) {
			if err := l.lexTag(delimVarStart, delimVarEnd, tokVarStart, tokVarEnd); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(rest, delimBlockStart) {
			if err := l.lexTag(delimBlockStart, delimBlockEnd, tokBlockStart, tokBlockEnd); err != nil {
				return err
			}
			continue
		}
		l.lexText()
	}
	l.emit(tokEOF, "")
	return nil
}

// lexText consumes raw text up to the next delimiter (or EOF).
func (l *lexer) lexText() {
	start := l.pos
	startLine := l.line
	for l.pos < len(l.src) {
		rest := l.src[l.pos:]
		if strings.HasPrefix(rest, delimCommentStart) || strings.HasPrefix(rest, delimVarStart) || strings.HasPrefix(rest, delimBlockStart) {
			break
		}
		if l.src[l.pos] == '\n' {
			l.line++
		}
		l.pos++
	}
	text := l.src[start:l.pos]
	if l.trimNextTextLeft {
		text = strings.TrimLeft(text, " \t\r\n")
		l.trimNextTextLeft = false
	}
	if text == "" {
		return
	}
	l.toks = append(l.toks, token{kind: tokText, val: text, line: startLine})
}

// lexComment consumes a {# ... #} block, honoring {#- and -#} trimming.
func (l *lexer) lexComment() error {
	startLine := l.line
	l.pos += len(delimCommentStart)
	trimLeft := false
	if l.pos < len(l.src) && l.src[l.pos] == '-' {
		trimLeft = true
		l.pos++
	}
	end := strings.Index(l.src[l.pos:], delimCommentEnd)
	if end == -1 {
		return l.errorf(startLine, "unclosed comment")
	}
	body := l.src[l.pos : l.pos+end]
	trimRight := strings.HasSuffix(body, "-")
	l.line += strings.Count(l.src[l.pos:l.pos+end], "\n")
	l.pos += end + len(delimCommentEnd)
	if trimLeft {
		l.trimTrailingWhitespaceOfLastText()
	}
	if trimRight {
		l.trimNextTextLeft = true
	}
	return nil
}

// lexTag consumes a {{ ... }} or {% ... %} tag, tokenizing its contents as
// expression tokens.
func (l *lexer) lexTag(start, end string, startKind, endKind tokenKind) error {
	startLine := l.line
	l.pos += len(start)
	trimLeft := false
	if l.pos < len(l.src) && l.src[l.pos] == '-' {
		trimLeft = true
		l.pos++
	}
	if trimLeft {
		l.trimTrailingWhitespaceOfLastText()
	}
	l.emitAt(startKind, start, startLine)

	for {
		l.skipWhitespace()
		if l.pos >= len(l.src) {
			return l.errorf(startLine, "unclosed tag, expected %q", end)
		}
		rest := l.src[l.pos:]
		if strings.HasPrefix(rest, "-"+end) {
			l.pos += 1 + len(end)
			l.trimNextTextLeft = true
			l.emitAt(endKind, end, l.line)
			return nil
		}
		if strings.HasPrefix(rest, end) {
			l.pos += len(end)
			l.emitAt(endKind, end, l.line)
			return nil
		}
		if err := l.lexExprToken(); err != nil {
			return err
		}
	}
}

func (l *lexer) skipWhitespace() {
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		if c == '\n' {
			l.line++
		}
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			l.pos++
			continue
		}
		break
	}
}

func (l *lexer) lexExprToken() error {
	c := l.src[l.pos]
	switch {
	case c == '\'' || c == '"':
		return l.lexString(c)
	case isDigit(c):
		l.lexNumber()
		return nil
	case isNameStart(c):
		l.lexName()
		return nil
	default:
		return l.lexOperatorOrPunct()
	}
}

func (l *lexer) lexString(quote byte) error {
	line := l.line
	l.pos++ // opening quote
	var sb strings.Builder
	for {
		if l.pos >= len(l.src) {
			return l.errorf(line, "unterminated string literal")
		}
		c := l.src[l.pos]
		if c == quote {
			l.pos++
			break
		}
		if c == '\\' && l.pos+1 < len(l.src) {
			next := l.src[l.pos+1]
			switch next {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case 'r':
				sb.WriteByte('\r')
			case '\\', '\'', '"':
				sb.WriteByte(next)
			default:
				sb.WriteByte(c)
				sb.WriteByte(next)
			}
			l.pos += 2
			continue
		}
		if c == '\n' {
			l.line++
		}
		sb.WriteByte(c)
		l.pos++
	}
	l.toks = append(l.toks, token{kind: tokString, val: sb.String(), line: line})
	return nil
}

func (l *lexer) lexNumber() {
	line := l.line
	start := l.pos
	for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
		l.pos++
	}
	if l.pos < len(l.src) && l.src[l.pos] == '.' && l.pos+1 < len(l.src) && isDigit(l.src[l.pos+1]) {
		l.pos++
		for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
			l.pos++
		}
	}
	l.toks = append(l.toks, token{kind: tokNumber, val: l.src[start:l.pos], line: line})
}

func (l *lexer) lexName() {
	line := l.line
	start := l.pos
	for l.pos < len(l.src) && isNamePart(l.src[l.pos]) {
		l.pos++
	}
	l.toks = append(l.toks, token{kind: tokName, val: l.src[start:l.pos], line: line})
}

func (l *lexer) lexOperatorOrPunct() error {
	line := l.line
	rest := l.src[l.pos:]
	for _, op := range twoCharOperators {
		if strings.HasPrefix(rest, op) {
			l.pos += len(op)
			l.toks = append(l.toks, token{kind: tokOperator, val: op, line: line})
			return nil
		}
	}
	c := l.src[l.pos]
	if strings.IndexByte(punctuationChars, c) >= 0 {
		l.pos++
		l.toks = append(l.toks, token{kind: tokPunctuation, val: string(c), line: line})
		return nil
	}
	if strings.IndexByte(singleCharOperators, c) >= 0 {
		l.pos++
		l.toks = append(l.toks, token{kind: tokOperator, val: string(c), line: line})
		return nil
	}
	if c == '/' || c == '%' {
		l.pos++
		l.toks = append(l.toks, token{kind: tokOperator, val: string(c), line: line})
		return nil
	}
	return l.errorf(line, "unexpected character %q", string(c))
}

func (l *lexer) trimTrailingWhitespaceOfLastText() {
	if n := len(l.toks); n > 0 && l.toks[n-1].kind == tokText {
		l.toks[n-1].val = strings.TrimRight(l.toks[n-1].val, " \t\r\n")
	}
}

func (l *lexer) emit(kind tokenKind, val string) {
	l.toks = append(l.toks, token{kind: kind, val: val, line: l.line})
}

func (l *lexer) emitAt(kind tokenKind, val string, line int) {
	l.toks = append(l.toks, token{kind: kind, val: val, line: line})
}

func (l *lexer) errorf(line int, format string, args ...any) error {
	return &TemplateError{Template: l.name, Line: line, Msg: fmt.Sprintf(format, args...)}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isNameStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isNamePart(c byte) bool {
	return isNameStart(c) || isDigit(c)
}
