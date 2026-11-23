package desktop

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	winoptions "github.com/wailsapp/wails/v2/pkg/options/windows"
	"golang.org/x/sys/windows"
)

var dpiOnce sync.Once

func setDPIAwareness() {
	dpiOnce.Do(func() {
		user32 := windows.NewLazySystemDLL("user32.dll")
		if result, _, _ := user32.NewProc("SetProcessDpiAwarenessContext").Call(^uintptr(3)); result != 0 {
			return
		}
		_, _, _ = user32.NewProc("SetProcessDPIAware").Call()
	})
}

type Config struct {
	Title   string
	Width   int
	Height  int
	DataDir string
	Assets  fs.FS
	Handler http.Handler
}

func Run(cfg Config) error {
	setDPIAwareness()
	if cfg.Assets == nil {
		return errors.New("desktop: 缺少前端资源")
	}
	if cfg.Handler == nil {
		return errors.New("desktop: 缺少 HTTP handler")
	}
	title := cfg.Title
	if title == "" {
		title = "ReAssay"
	}
	width := cfg.Width
	if width <= 0 {
		width = 1200
	}
	height := cfg.Height
	if height <= 0 {
		height = 760
	}
	dataDir := cfg.DataDir
	if dataDir == "" {
		if base, err := os.UserConfigDir(); err == nil {
			dataDir = filepath.Join(base, "ReAssay", "webview2")
		} else {
			dataDir = filepath.Join(os.TempDir(), "reassay-webview2")
		}
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return fmt.Errorf("desktop: 建 WebView2 数据目录 %s：%w", dataDir, err)
	}
	return wails.Run(&options.App{
		Title:            title,
		Width:            width,
		Height:           height,
		MinWidth:         960,
		MinHeight:        640,
		BackgroundColour: options.NewRGB(0x1b, 0x19, 0x16),
		AssetServer: &assetserver.Options{
			Assets:  cfg.Assets,
			Handler: cfg.Handler,
		},
		Windows: &winoptions.Options{
			WebviewUserDataPath: dataDir,
		},
	})
}
