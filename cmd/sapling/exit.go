package main

// cliError lets a command's RunE choose its own process exit code instead
// of main's default of 1 — e.g. so "sapling validate" can distinguish
// "the theme has real problems" (1, an expected outcome) from "validate
// itself couldn't run" (2, a config/tool failure), the same distinction
// ESLint and similar tools make.
//
// err, if non-nil, is what main prints to stderr. If nil, the command has
// already explained itself in full (e.g. validate's own report on
// stdout), and main prints nothing further.
type cliError struct {
	code int
	err  error
}

func (e *cliError) Error() string {
	if e.err == nil {
		return ""
	}
	return e.err.Error()
}

func (e *cliError) Unwrap() error { return e.err }
