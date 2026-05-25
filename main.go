package main

import (
	"fmt"

	"github.com/jesuskcapellan/gator/internal/config"
)

func main() {
	conf := config.Read()
	conf.SetUser("jesuskcapellan")
	conf = config.Read()
	fmt.Printf("Database URL: %s\n", conf.URL)
	fmt.Printf("Current User: %s\n", conf.CurrentUser)
}
