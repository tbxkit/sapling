package sapling

import "fmt"

// TemplateError is returned for lex, parse, and render failures. It carries
// the template name and line number where possible so failures are easy to
// trace back to source.
type TemplateError struct {
	Template string
	Line     int
	Msg      string
}

func (e *TemplateError) Error() string {
	switch {
	case e.Template == "" && e.Line <= 0:
		return e.Msg
	case e.Template == "":
		return fmt.Sprintf("line %d: %s", e.Line, e.Msg)
	case e.Line <= 0:
		return fmt.Sprintf("%s: %s", e.Template, e.Msg)
	default:
		return fmt.Sprintf("%s:%d: %s", e.Template, e.Line, e.Msg)
	}
}

// NotFoundError is returned by a Loader when a template name does not
// resolve to any source.
type NotFoundError struct {
	Name string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("template %q not found", e.Name)
}
