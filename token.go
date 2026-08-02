package sapling

// tokenKind identifies the lexical category of a token.
type tokenKind int

const (
	tokEOF tokenKind = iota
	tokText
	tokVarStart   // {{ or {{-
	tokVarEnd     // }} or -}}
	tokBlockStart // {% or {%-
	tokBlockEnd   // %} or -%}
	tokName
	tokNumber
	tokString
	tokOperator    // + - * / % ~ ** // == != < > <= >= = ? : ??
	tokPunctuation // . , ( ) [ ] { } |
)

// token is a single lexical token produced by the lexer.
type token struct {
	kind tokenKind
	val  string
	line int
}

func (t token) is(kind tokenKind, val string) bool {
	return t.kind == kind && t.val == val
}

func (t token) test(kind tokenKind) bool {
	return t.kind == kind
}
