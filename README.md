# go-newtype

A small, opinionated toolkit for managing **newtypes** (strongly-typed wrappers) in Go without the usual operational overhead.

`go-newtype` is designed for projects where **typed identifiers and value wrappers are the correct design choice**, but become painful to maintain at scale.

---

## What is a “newtype”?

In this project, a **newtype** refers to a *strongly-typed wrapper* defined by declaring a distinct Go type over an existing primitive type.

```go
type UserID string
type OrderID string
```

Unlike a true type alias (`type Alias = string`), a newtype defines a **distinct type** at compile time.
This prevents accidental mix-ups—such as passing an `OrderID` where a `UserID` is expected—while keeping the underlying representation efficient.

In Go codebases, this pattern is widely used to improve **type safety**, **API clarity**, and **long-term correctness**.

---

## Motivation

While newtypes are a well-established best practice in Go, they tend to become **painful to maintain at scale**.

As projects grow, teams often encounter the same issues repeatedly:

* JSON marshal / unmarshal logic duplicated per type
* `sql.Scanner` / `driver.Valuer` implemented inconsistently
* Prefix rules (`usr_`, `ord_`) scattered across the codebase
* Zero-value handling differs by author
* Test helpers grow ad hoc

Over time, these costs accumulate.
As a result, teams often **stop introducing newtypes altogether**, even though they significantly improve correctness.

`go-newtype` addresses this by treating **newtypes as a system**, not as isolated, one-off definitions.

---

## Design Goals

* Encourage **more** newtypes, not fewer
* Make newtypes cheap to add and safe to use
* Avoid code generation and templates
* Keep behavior explicit and predictable
* Stay idiomatic to Go

---

## Core Concept

`go-newtype` provides **generic building blocks** to define newtypes with consistent behavior.

```go
package user

import "github.com/mickamy/go-newtype"

// usrPrefix provides "usr_" prefix.
type usrPrefix struct{}
func (usrPrefix) Prefix() string { return "usr_" }

// max32 provides max length 32.
type max32 struct{}
func (max32) MaxLen() int { return 32 }

// min5 provides min length 5.
type min5 struct{}
func (min5) MinLen() int { return 5 }

// ID is a strongly-typed string identifier.
type ID = newtype.String[newtype.Required, newtype.AndString[
	newtype.Prefix[usrPrefix],
	newtype.AndString[
		newtype.MinLen[min5],
		newtype.MaxLen[max32],
	],
]]
```

Each newtype is defined by:

* A **primitive wrapper** (`String`, `Int64`, ...)
* A **zero-value mode** (`Required` or `Optional`)
* A **single rule type**, which can be composed via `And*`

---

## Creating Values

New values are created through constructors, not literals.

```go
id, err := newtype.NewString[newtype.Required, userIDRule]("usr_123")
if err != nil {
	return err
}
```

This ensures:

* Required types cannot be empty
* Invalid values never enter the system

---

## Zero-Value Semantics

Zero values are explicit and consistent.

* `Required`: zero value is invalid
* `Optional`: zero value represents absence

This removes ambiguity around empty strings, zero numbers, or sentinel values.

---

## Supported Primitives

Currently supported primitives:

* `String`
* `Int64`

Each primitive provides:

* Validation via rule composition
* Explicit zero-value semantics
* Built-in integrations (JSON / SQL / text)

Additional primitives can be added without affecting existing ones.

---

## Built-in Integrations

Newtypes automatically support common Go infrastructure:

* `encoding/json`
* `encoding/text`
* `database/sql` (`Scanner`, `Valuer`)
* `fmt.Stringer`
* `fmt.GoStringer`

No per-type boilerplate is required.

---

## Rule Composition

Rules are explicit, composable, and primitive-specific.

* `Prefix`, `MinLen`, `MaxLen`, `Regex` for `String`
* `Min`, `Max` for `Int64`

Rules are combined using `AndString` or `AndInt64`. Nesting allows arbitrary-length composition.

```go
type AgeRule = newtype.AndInt64[
	newtype.Min[Min18],
	newtype.Max[Max120],
]

type Age = newtype.Int64[newtype.Required, AgeRule]
```

---

## Comparison and Safety

Newtypes are:

* Comparable when the underlying type allows it
* Not implicitly convertible to their base type

This prevents accidental misuse while preserving performance.

---

## What go-newtype Is Not

* Not a validation framework for business rules
* Not a replacement for domain modeling
* Not a code generator

`go-newtype` focuses strictly on **type safety and consistency**, not business semantics.

---

## When to Use

`go-newtype` is a good fit when:

* Your project uses many identifiers or wrapped primitives
* You care about preventing accidental value mix-ups
* You want correctness enforced by the type system
* Boilerplate is stopping you from using newtypes consistently

---

## When Not to Use

* Small scripts or prototypes
* Codebases that intentionally rely on untyped primitives

---

## Philosophy

> Correctness should be cheap.

Newtypes improve correctness, but only if teams can afford to use them everywhere.
`go-newtype` exists to remove that friction.

---

## License

[MIT](./LICENSE)
