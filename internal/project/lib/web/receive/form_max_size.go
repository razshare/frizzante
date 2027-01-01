package receive

import (
	"log"
	"os"
	"strconv"
)

var FormMaxSize int64 = 2097152

func init() {
	if val := os.Getenv("FRIZZANTE_FORM_MAX_SIZE"); val != "" {
		var prs int64
		var err error
		if prs, err = strconv.ParseInt(val, 10, 64); err != nil {
			log.Fatal(err)
			return
		}
		FormMaxSize = prs
	}
}
