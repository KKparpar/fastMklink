package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// 把从资源管理器拖入窗口的文件路径转发给前端。
	application.RegisterEvent[[]string]("files-dropped")
}

func main() {
	mklinkService := &MklinkService{}

	// Create a new Wails application by providing the necessary options.
	// 'Services' lists the Go structs whose methods are exposed to the frontend.
	app := application.New(application.Options{
		Name:        "fastMklink",
		Description: "快速创建 Windows mklink 符号链接",
		Services: []application.Service{
			application.NewService(mklinkService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Create the main window.
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "fastMklink - 快速创建符号链接",
		Width:            1040,
		Height:           760,
		MinWidth:         820,
		MinHeight:        600,
		EnableFileDrop:   true,
		BackgroundColour: application.NewRGB(244, 247, 251), // 默认白天方案的背景色
		URL:              "/",
	})
	mklinkService.setWindow(win)

	// 拖入窗口的文件/文件夹直接交给前端添加到源列表。
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		files := event.Context().DroppedFiles()
		if len(files) > 0 {
			app.Event.Emit("files-dropped", files)
		}
	})

	// Run the application. This blocks until the application has been exited.
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
