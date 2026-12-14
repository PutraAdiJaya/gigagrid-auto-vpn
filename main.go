package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	
	"vpnmanager/internal/vpn"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

func main() {
	// Handle --ras-selftest flag
	if len(os.Args) > 1 && os.Args[1] == "--ras-selftest" {
		runRasSelfTest()
		return
	}
	
	if !acquireSingleInstance() {
		return
	}
	defer releaseSingleInstance()

	app := NewApp()

	err := wails.Run(&options.App{
		Title:       "VPN Manager",
		Width:       960,
		Height:      560,
		MinWidth:    720,
		MinHeight:   420,
		StartHidden: app.startHidden(),
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 24, G: 24, B: 27, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
		},
		Mac: &mac.Options{
			TitleBar: &mac.TitleBar{
				TitlebarAppearsTransparent: true,
				HideTitle:                  false,
				HideTitleBar:               false,
				FullSizeContent:            true,
				UseToolbar:                 false,
			},
			About: &mac.AboutInfo{
				Title:   "VPN Manager",
				Message: "A lightweight Windows VPN manager",
				Icon:    icon,
			},
		},
		Linux: &linux.Options{
			Icon: icon,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

func runRasSelfTest() {
	// Initialize logger
	logger, err := vpn.NewLogger()
	if err != nil {
		fmt.Printf("Warning: could not initialize logger: %v\n", err)
	}
	
	// Create RAS manager with logger
	ras := vpn.NewRASManagerWithLogger(logger)
	
	// Run self-test - the RAS implementation has a RasSelfTest method
	// We need to type assert to access it
	type selfTester interface {
		RasSelfTest() string
	}
	
	if tester, ok := ras.(selfTester); ok {
		results := tester.RasSelfTest()
		fmt.Println(results)
		
		if logger != nil {
			fmt.Printf("\nResults also written to: %s\n", logger.GetLogPath())
		}
	} else {
		fmt.Println("RAS self-test not available on this platform")
	}
}
