package apps

import (
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/term"
	"github.com/razshare/frizzante/v2/internal/project/lib/tui/console"
)

func Render(app *App, value string) {
	_, height, _ := term.GetSize(app.Stdout.Fd())
	const MoveToTopLeft = "\033[H"
	const ClearUntilEnd = "\033[0J"
	const MoveToColumnStart = "\x1b[1G"
	const ClearLine = "\x1b[2K"
	var builder strings.Builder
	var content []string
	var followsCr bool
	defer func() {
		app.Content = content
		app.Height = height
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
	if offset = len(content) - height; offset < 0 {
		offset = 0
	}
	_ = offset
	builder.WriteString("\r")
	builder.WriteString(MoveToTopLeft)
	for index := 0; index < len(content); index++ {
		if index < offset {
			frame := content[index]
			if sequences := strings.Join(console.RegexAnsi.FindAllString(frame, -1), ""); sequences != "" {
				builder.WriteString(sequences)
			}
			continue
		}
		frame := content[index]
		var expected string
		if index < len(app.Content) {
			expected = app.Content[index]
		}
		if changed := frame != expected || app.Height != height || offset > 0; changed {
			builder.WriteString(ClearLine)
			builder.WriteString(frame)
		}
		if index+1 < len(content) {
			builder.WriteString(MoveToColumnStart)
			builder.WriteString(console.MoveDown(1))
		} else {
			builder.WriteString(MoveToColumnStart)
			builder.WriteString("\r")
			builder.WriteString(console.MoveRight(utf8.RuneCountInString(console.Printable(frame))))
		}
	}
	builder.WriteString(ClearUntilEnd)
	_, _ = app.Stdout.WriteString(builder.String())
}
