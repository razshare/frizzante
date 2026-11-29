package main

import (
	"log"

	"github.com/razshare/frizzante/v2/internal/project/lib/console"
)

var err = console.Start(func(next func() console.Event) {
	for {
		event := next()
		if console.IsCtrlC(event) {
			return
		}
		console.Text(string(event.Data))
	}
})

func main() {
	if err != nil {
		log.Fatal(err)
	}
}
