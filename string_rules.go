package newtype

import (
	"regexp"
	"strings"
	"sync"
)

// StringRule validates a raw string before it becomes a newtype.
type StringRule interface {
	rule()
	validate(raw string) error
}

// AndString composes two rules (A then B).
// Nesting AndString allows arbitrary-length composition.
type AndString[A StringRule, B StringRule] struct{}

func (AndString[A, B]) rule() {}

func (AndString[A, B]) validate(raw string) error {
	var a A
	if err := a.validate(raw); err != nil {
		return err
	}
	var b B
	if err := b.validate(raw); err != nil {
		return err
	}
	return nil
}

// MaxLenProvider provides a maximum length.
// NOTE: Must be exported to allow implementations in other packages.
type MaxLenProvider interface {
	MaxLen() int
}

// MaxLen enforces maximum string length.
type MaxLen[N MaxLenProvider] struct{}

func (MaxLen[N]) rule() {}

func (r MaxLen[N]) validate(raw string) error {
	var n N
	mx := n.MaxLen()
	if mx <= 0 {
		return nil
	}
	if len(raw) > mx {
		return wrapRuleErr(r, ErrTooLong)
	}
	return nil
}

// MinLenProvider provides a minimum length.
// NOTE: Exported to allow implementations in other packages.
type MinLenProvider interface {
	MinLen() int
}

// MinLen enforces minimum string length.
type MinLen[N MinLenProvider] struct{}

func (MinLen[N]) rule() {}

func (r MinLen[N]) validate(raw string) error {
	var n N
	min := n.MinLen()
	if min <= 0 {
		return nil
	}
	if len(raw) < min {
		return wrapRuleErr(r, ErrTooShort)
	}
	return nil
}

// PrefixProvider provides a prefix string.
// NOTE: Must be exported to allow implementations in other packages.
type PrefixProvider interface {
	Prefix() string
}

// Prefix enforces a fixed prefix on string identifiers.
type Prefix[P PrefixProvider] struct{}

func (Prefix[P]) rule() {}

func (r Prefix[P]) validate(raw string) error {
	var p P
	prefix := p.Prefix()
	if prefix == "" {
		return nil
	}
	if !strings.HasPrefix(raw, prefix) {
		return wrapRuleErr(r, ErrInvalidPrefix)
	}
	return nil
}

// RegexProvider provides a regex pattern.
// NOTE: Exported to allow implementations in other packages.
type RegexProvider interface {
	Pattern() string
}

// Regex enforces a regex pattern match.
// The compiled regexp is cached per rule type.
type Regex[P RegexProvider] struct{}

func (Regex[P]) rule() {}

var stringRegexCache sync.Map // map[reflect.Type]*regexp.Regexp

func (r Regex[P]) validate(raw string) error {
	var p P
	pat := p.Pattern()
	if pat == "" {
		return nil
	}

	re := cachedRegexp[Regex[P]](pat)
	if !re.MatchString(raw) {
		return wrapRuleErr(r, ErrInvalidRegex)
	}
	return nil
}

func cachedRegexp[T any](pattern string) *regexp.Regexp {
	// Keyed by the concrete type of P.
	key := typeKey[T]()

	if v, ok := stringRegexCache.Load(key); ok {
		return v.(*regexp.Regexp)
	}

	re := regexp.MustCompile(pattern)
	actual, _ := stringRegexCache.LoadOrStore(key, re)
	return actual.(*regexp.Regexp)
}
