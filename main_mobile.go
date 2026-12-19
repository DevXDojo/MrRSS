//go:build !server && (android || ios)

package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"log/slog"
	"net/http"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"MrRSS/internal/advertisement"
	"MrRSS/internal/ai"
	"MrRSS/internal/database"
	"MrRSS/internal/feed"
	handlers "MrRSS/internal/handlers/core"
	"MrRSS/internal/mobileapi"
	"MrRSS/internal/routes"
	"MrRSS/internal/translation"
	"MrRSS/internal/utils/fileutil"
)

//go:embed frontend/dist ads.json
var mobileFiles embed.FS

// A recreated Android Activity reattaches its bridge to the running Go runtime.
var startMobile sync.Once

func main() {
	startMobile.Do(runMobile)
}

func runMobile() {
	root := application.Mobile.StoragePath()
	if !filepath.IsAbs(root) {
		log.Fatal("Mobile app storage is unavailable")
	}
	if err := fileutil.ConfigureDataDir(filepath.Join(root, "MrRSS")); err != nil {
		log.Fatal(err)
	}
	path, err := fileutil.GetDBPath()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.NewDB(path)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	profiles := ai.NewProfileProvider(db)
	translator := translation.NewDynamicTranslatorWithCache(db, db)
	translator.SetProfileProvider(profiles)
	h := handlers.NewHandler(db, feed.NewFetcher(db), translator, profiles)
	h.BackgroundContext = ctx
	ads, err := mobileFiles.ReadFile("ads.json")
	if err != nil {
		log.Fatal(err)
	}
	h.Advertisements = advertisement.New(ads)
	mux := http.NewServeMux()
	routes.RegisterAPIRoutes(mux, h)
	api := routes.WrapWithMiddleware(mux, routes.DefaultConfig())
	assets, err := fs.Sub(mobileFiles, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}
	frontend := application.BundledAssetFileServer(assets)
	index, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		log.Fatal(err)
	}
	var bridge *mobileapi.Transport
	var services []application.Service
	if runtime.GOOS == "android" {
		bridge = mobileapi.New(api)
		services = append(services, application.NewService(bridge))
		api = mobileapi.Resources(api)
	}
	frontend = mobileapi.Assets(bridge, index, frontend)

	app := application.New(application.Options{
		Name:                        "MrRSS",
		LogLevel:                    slog.LevelError,
		DisableDefaultSignalHandler: true,
		Services:                    services,
		Assets: application.AssetOptions{
			Handler: &routes.AssetHandler{API: api, Frontend: frontend},
		},
	})
	h.SetApp(app)
	app.Window.NewWithOptions(application.WebviewWindowOptions{URL: "/"})
	go h.StartBackgroundScheduler(ctx)
	if err := app.Run(); err != nil {
		log.Print(err)
	}
}
