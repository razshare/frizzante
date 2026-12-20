package draw

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/razshare/frizzante/v2/internal/project/lib/core/text"
)

func Box(opt BoxOptions) string {
	val := opt.Value
	thm := opt.Theme
	var bcol string
	switch opt.BorderType {
	case BoxTypeSuccess:
		bcol = Color(thm.Success)
	case BoxTypeDanger:
		bcol = Color(thm.Danger)
	case BoxTypeWarning:
		bcol = Color(thm.Warning)
	case BoxTypeInfo:
		bcol = Color(thm.Info)
	case BoxTypeTip:
		bcol = Color(thm.Tip)
	case BoxTypePrimary:
		bcol = Color(thm.Primary)
	case BoxTypeSecondary:
		bcol = Color(thm.Secondary)
	}
	var vcol string
	switch opt.ValueType {
	case BoxTypeSuccess:
		vcol = Color(thm.Success)
	case BoxTypeDanger:
		vcol = Color(thm.Danger)
	case BoxTypeWarning:
		vcol = Color(thm.Warning)
	case BoxTypeInfo:
		vcol = Color(thm.Info)
	case BoxTypeTip:
		vcol = Color(thm.Tip)
	case BoxTypePrimary:
		vcol = Color(thm.Primary)
	case BoxTypeSecondary:
		vcol = Color(thm.Secondary)
	}
	var bld strings.Builder
	var w int
	for l := range strings.SplitSeq(val, "\n") {
		var trm string
		if trm = strings.TrimSpace(l); trm == "" {
			continue
		}
		cnt := strings.TrimSpace(fmt.Sprintf(
			"%s║%s %s %s║%s",
			bcol, Bleach,
			fmt.Sprintf("%s%s%s", vcol, trm, Bleach),
			bcol, Bleach,
		))
		if w2 := utf8.RuneCountInString(text.Printable(trm)); w2 > w {
			w = w2
		}
		bld.WriteString(cnt + "\n")
	}
	body := bld.String()
	bld.Reset()
	bld.WriteString(fmt.Sprintf("%s╔%s", bcol, Bleach))
	bld.WriteString(fmt.Sprintf("%s%s%s", bcol, strings.Repeat("═", w+2), Bleach))
	bld.WriteString(fmt.Sprintf("%s╗%s\n", bcol, Bleach))
	bld.WriteString(body)
	bld.WriteString(fmt.Sprintf("%s╚%s", bcol, Bleach))
	bld.WriteString(fmt.Sprintf("%s%s%s", bcol, strings.Repeat("═", w+2), Bleach))
	bld.WriteString(fmt.Sprintf("%s╝%s", bcol, Bleach))
	bld.WriteString("\n")
	return bld.String()
}
