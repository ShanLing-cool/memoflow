package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"memoflow/internal/winapi"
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
		winapi.ShowErrorBox(appWindowTitle+" 启动失败", fmt.Sprintf("初始化本地数据失败：%v\n\n请检查数据目录 %%AppData%%\\MemoFlow 权限或备份文件。", err))
		os.Exit(1)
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
		winapi.ShowErrorBox(appWindowTitle+" 运行失败", fmt.Sprintf("启动窗口失败：%v", err))
		os.Exit(1)
	}
}
