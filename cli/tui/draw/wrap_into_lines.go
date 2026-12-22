package draw

import (
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func WrapIntoLines(bw bool, wdt int, val string) []string {
	if wdt <= 0 {
		return strings.Split(val, "\n")
	}
	lns := strings.Split(val, "\n")
	res := make([]string, 0)
	for _, ln := range lns {
		if ln == "" {
			continue
		}
		var lnw int
		if lnw = utf8.RuneCountInString(text.Printable(ln)); lnw <= wdt {
			res = append(res, ln)
			continue
		}
		if !bw {
			for i := 0; i < lnw; i += wdt {
				if i < lnw {
					if end := i + wdt; end <= lnw {
						val2 := ln[i:end]
						res = append(res, val2)
						continue
					}
				}
				val2 := ln[i:]
				res = append(res, val2)
			}
			continue
		}
		tks := strings.Fields(ln)
		if len(tks) == 0 {
			res = append(res, ln)
			continue
		}
		cln := ""
		for _, tk := range tks {
			if cln == "" {
				cln = tk
			} else if utf8.RuneCountInString(text.Printable(cln))+1+utf8.RuneCountInString(text.Printable(tk)) <= wdt {
				cln += " " + tk
			} else {
				res = append(res, cln)
				cln = tk
			}
		}
		if cln != "" {
			res = append(res, cln)
		}
	}
	return res
}
