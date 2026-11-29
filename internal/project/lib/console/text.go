package console

func Text(values ...string) {
	_, _ = Out.Write([]byte("\033[0m"))
	for _, value := range values {
		_, _ = Out.Write([]byte(value))
	}
	_, _ = Out.Write([]byte("\033[0m"))
}
