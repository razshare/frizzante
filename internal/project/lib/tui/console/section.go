package console

import "fmt"

func Section(value string) string {
	return fmt.Sprintf("%s%s%s", Bold, value, Bleach)
}
