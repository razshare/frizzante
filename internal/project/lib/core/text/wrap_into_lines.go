package text

import (
	"strings"
	"unicode/utf8"
)

func WrapIntoLines(bw bool, wdt int, val string) []string {
	if wdt <= 0 {
		return strings.Split(val, "\n")
	}
	lns := make([]string, 0)
	for ln := range strings.SplitSeq(val, "\n") {
		if ln == "" {
			continue
		}
		var lnw int
		if lnw = utf8.RuneCountInString(Printable(ln)); lnw <= wdt {
			lns = append(lns, ln)
			continue
		}
		if bw {
			for i := 0; i < lnw; i += wdt {
				if i < lnw {
					if end := i + wdt; end <= lnw {
						val2 := ln[i:end]
						lns = append(lns, val2)
						continue
					}
				}
				val2 := ln[i:]
				lns = append(lns, val2)
			}
			continue
		}
		tks := strings.Fields(ln)
		if len(tks) == 0 {
			lns = append(lns, ln)
			continue
		}
		cln := ""
		for _, tk := range tks {
			if cln == "" {
				cln = tk
			} else if utf8.RuneCountInString(Printable(cln))+1+utf8.RuneCountInString(Printable(tk)) <= wdt {
				cln += " " + tk
			} else {
				lns = append(lns, cln)
				cln = tk
			}
		}
		if cln != "" {
			lns = append(lns, cln)
		}
	}
	return lns
}
