package console

import (
	"strings"
	"unicode/utf8"
)

func AppRender(app *App, event AppEvent, value string) {
	const MoveToTopLeft = "\033[H"
	const ClearUntilEnd = "\033[0J"
	const MoveToColumnStart = "\x1b[1G"
	const ClearLine = "\x1b[2K"
	var builder strings.Builder
	var content []string
	var followsCr bool
	defer func() {
		app.Content = content
		app.Height = event.Height
		builder.Reset()
	}()
	for _, character := range value {
		if character == '\n' {
			if !followsCr {
				builder.WriteRune('\r')
			}
			builder.WriteRune(character)
			line := builder.String()
			lineLength := len(line)
			content = append(content, line[:lineLength-2])
			builder.Reset()
			continue
		}
		builder.WriteRune(character)
		followsCr = character == '\r'
	}
	var offset int
	if offset = len(content) - event.Height; offset < 0 {
		offset = 0
	}
	_ = offset
	//builder := out
	builder.WriteString("\r")
	builder.WriteString(MoveToTopLeft)
	for index := 0; index < len(content); index++ {
		if index < offset {
			value := content[index]
			if sequences := strings.Join(RegexAnsi.FindAllString(value, -1), ""); sequences != "" {
				builder.WriteString(sequences)
			}
			continue
		}
		value := content[index]
		var expected string
		if index < len(app.Content) {
			expected = app.Content[index]
		}
		if changed := value != expected || app.Height != event.Height || offset > 0; changed {
			builder.WriteString(ClearLine)
			builder.WriteString(value)
		}
		if index+1 < len(content) {
			builder.WriteString(MoveToColumnStart)
			builder.WriteString(MoveDown(1))
		} else {
			builder.WriteString(MoveToColumnStart)
			builder.WriteString("\r")
			builder.WriteString(MoveRight(utf8.RuneCountInString(Printable(value))))
		}
	}
	builder.WriteString(ClearUntilEnd)
	_, _ = app.Stdout.WriteString(builder.String())
}
