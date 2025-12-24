package newtype_test

import (
	"github.com/mickamy/go-newtype"
)

type UsrPrefix struct{}

func (UsrPrefix) Prefix() string { return "usr_" }

type Max32 struct{}

func (Max32) MaxLen() int { return 32 }

type Min5 struct{}

func (Min5) MinLen() int { return 5 }

type UserRule = newtype.AndString[
	newtype.Prefix[UsrPrefix],
	newtype.AndString[
		newtype.MinLen[Min5],
		newtype.MaxLen[Max32],
	],
]

type UserID = newtype.String[newtype.Required, UserRule]
type OptUserID = newtype.String[newtype.Optional, UserRule]

type Min18 struct{}

func (Min18) Min() int64 { return 18 }

type Max120 struct{}

func (Max120) Max() int64 { return 120 }

type AgeRule = newtype.AndInt64[
	newtype.Min[Min18],
	newtype.Max[Max120],
]

type Age = newtype.Int64[newtype.Required, AgeRule]
type OptAge = newtype.Int64[newtype.Optional, AgeRule]
