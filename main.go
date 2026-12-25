package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var trayIconBytes []byte

func hasMinimizedFlag(args []string) bool {
	for _, arg := range args {
		if arg == "--minimized" {
			return true
		}
	}
	return false
}

func main() {
	startHidden := hasMinimizedFlag(os.Args[1:])
	app, err := NewApp(trayIconBytes, startHidden)
	if err != nil {
		log.Fatalf("初始化轻记 MemoFlow 失败: %v", err)
	}

	err = wails.Run(&options.App{
		Title:       appWindowTitle,
		Width:       1180,
		Height:      760,
		MinWidth:    760,
		MinHeight:   540,
		StartHidden: startHidden,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 246, G: 247, B: 251, A: 1},
		OnStartup:        app.startup,
		OnBeforeClose:    app.beforeClose,
		OnShutdown:       app.shutdown,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "com.memoflow.desktop",
			OnSecondInstanceLaunch: func(secondInstanceData options.SecondInstanceData) {
				app.ShowAndFocusWindow()
			},
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
		},
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		log.Fatalf("运行轻记 MemoFlow 失败: %v", err)
	}
}
