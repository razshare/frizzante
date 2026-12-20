package text

import "regexp"

var RegexAnsi = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)
