package console

type Success func(message string)
type Tip func(message string)
type Warning func(message string)
type Message func(message string)
type Failure func(message string)
type Info func(message string)
type Input func(message string) string
type Confirm func(message string) bool
