package newtype

import "fmt"

// RuleError annotates an error with the rule type that produced it.
type RuleError struct {
	Rule string
	Err  error
}

func (e RuleError) Error() string {
	if e.Rule == "" {
		return e.Err.Error()
	}
	return fmt.Sprintf("newtype: rule %s: %v", e.Rule, e.Err)
}

func (e RuleError) Unwrap() error { return e.Err }

func wrapRuleErr(rule any, err error) error {
	if err == nil {
		return nil
	}
	// %T prints the concrete rule type (including generic params),
	// which is useful during debugging.
	return RuleError{Rule: fmt.Sprintf("%T", rule), Err: err}
}
