package main

import (
	"fmt"
	"log"
	"os"

	"github.com/t-kawata/wfhub/config"
	"github.com/t-kawata/wfhub/enum/mode"
	"github.com/t-kawata/wfhub/mode/am"
	"github.com/t-kawata/wfhub/mode/rt"

	// Import plugins to trigger init() registration
	_ "github.com/t-kawata/wfhub/plugins/control"
	_ "github.com/t-kawata/wfhub/plugins/sender"
	_ "github.com/t-kawata/wfhub/plugins/transform"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Missing 1st arg as mode to run.")
		return
	}
	m := os.Args[1]
	if m == "-h" || m == "--help" {
		fmt.Println(mode.Help())
		return
	}
	if m == "-v" {
		fmt.Printf("%s\n", config.VERSION)
		return
	}
	if !mode.IsValidMode(&m) {
		log.Fatal("Invalid mode.")
		return
	}
	switch m {
	case mode.RT.Val():
		rt.Run()
	case mode.AM.Val():
		am.Run()
	default:
		log.Fatal("Invalid mode selected.")
	}
}
