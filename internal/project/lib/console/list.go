package console

func Clear() {
	Text("\033[2J\033[H")
}
