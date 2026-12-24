//go:build windows || darwin

package desktop

import (
	"embed"
	"net/http"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func runGuide(handler http.Handler, prefix string) error {
	// Only serve the bundled Wails runtime and the per-window guide routes.
	mux := http.NewServeMux()
	mux.Handle("/wails/runtime.js", application.BundledAssetFileServer(embed.FS{}))
	mux.Handle("/", handler)
	app := application.New(application.Options{
		Name:   "LutraDesign",
		Assets: application.AssetOptions{Handler: mux, DisableLogging: true},
		Mac:    application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "连接中心 · LutraDesign", URL: prefix,
		Width: 880, Height: 650, MinWidth: 480, MinHeight: 580,
		Frameless:        true,
		BackgroundColour: application.NewRGB(255, 255, 255),
	})
	return app.Run()
}
