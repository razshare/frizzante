package console

type Success func(msg string)
type Tip func(msg string)
type Warning func(msg string)
type Failure func(msg string)
type Info func(msg string)
type Input func(msg string) string
type Confirm func(msg string) bool
