package main

import (
	"dcat/internal/app/nextapp"
	"dcat/internal/logger"
	"dcat/internal/ui/nextui"
	"flag"
	"fmt"
	"os"
	"path"

	"gioui.org/app"
	"gioui.org/unit"
)

// dcat_next
func main() {

	var storagePath string

	flag.StringVar(&storagePath, "storage", "", "path for storage")

	flag.Parse()

	if storagePath == "" {
		panic(fmt.Errorf("storage - required"))
	}

	log := logger.New()

	storagePath = path.Clean(storagePath)

	application := nextapp.NewNextApp(storagePath, log)

	// ui -------------------------------------------------
	go func() {
		w := new(app.Window)
		ui := nextui.NewUI(w, application, log)
		w.Option(
			app.Title("DCat next"),
			app.Size(unit.Dp(1024), unit.Dp(768)),
			app.MinSize(unit.Dp(800), unit.Dp(600)),
		)
		if err := ui.Run(w); err != nil {
			log.Error(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}()

	// This starts Gio main.
	app.Main()
}
