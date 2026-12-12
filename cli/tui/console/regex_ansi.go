package console

import "regexp"

var RegexAnsi = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)
