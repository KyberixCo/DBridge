package main

import (
	"context"
	"embed"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"oramcp/backend/audit"
	"oramcp/backend/hardening"
	"oramcp/backend/mcp"
	"oramcp/backend/oracle"
	"oramcp/backend/sshbridge"
	"oramcp/backend/storage"
)

//go:embed all:frontend/dist
var assets embed.FS

// Branding and window presentation. A branded build overrides them at link time:
//
//	-ldflags "-X 'main.appTitle=...' -X main.appBackground=#F5F5F5 -X main.appTheme=light"
var (
	appTitle      = "KYBERIX // DBRIDGE"
	appBackground = "#050505"
	appTheme      = "dark"
)

func parseHexColor(value string) (options.RGBA, bool) {
	trimmed := strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(trimmed) != 6 {
		return options.RGBA{}, false
	}
	channel := func(start int) (uint8, bool) {
		parsed, err := strconv.ParseUint(trimmed[start:start+2], 16, 8)
		if err != nil {
			return 0, false
		}
		return uint8(parsed), true
	}
	r, okR := channel(0)
	g, okG := channel(2)
	b, okB := channel(4)
	if !okR || !okG || !okB {
		return options.RGBA{}, false
	}
	return options.RGBA{R: r, G: g, B: b, A: 255}, true
}

func windowBackground() *options.RGBA {
	if color, ok := parseHexColor(appBackground); ok {
		return &color
	}
	return &options.RGBA{R: 5, G: 5, B: 5, A: 255}
}

func windowTheme() windows.Theme {
	if strings.EqualFold(appTheme, "light") {
		return windows.Light
	}
	return windows.Dark
}

func macAppearance() mac.AppearanceType {
	if strings.EqualFold(appTheme, "light") {
		return mac.NSAppearanceNameAqua
	}
	return mac.NSAppearanceNameDarkAqua
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "check" {
		initConsole()
		os.Exit(runCheckCLI(context.Background(), os.Args[2:], os.Stdin, os.Stdout, os.Stderr, func() (*hardening.Store, error) {
			return hardening.Open(hardening.DefaultPath())
		}))
	}
	if len(os.Args) > 1 && os.Args[1] == "hook" {
		initConsole()
		os.Exit(runHookCLI(context.Background(), os.Stdin, os.Stdout, os.Stderr, func() (*hardening.Store, error) {
			return hardening.Open(hardening.DefaultPath())
		}))
	}

	// Check for headless stdio MCP server mode (e.g. `dbridge --mcp` or `dbridge stdio`)
	if stdioModeIndex(os.Args[1:]) >= 0 {
		initConsole()
		if err := runStdioMCP(os.Args[1:]); err != nil {
			fmt.Fprintf(os.Stderr, "dbridge: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Create an instance of the app structure
	app := NewApp()

	// Create application with options matching Crimson-Duck-DM1 frameless architecture
	err := wails.Run(&options.App{
		Title:     appTitle,
		Width:     1280,
		Height:    850,
		MinWidth:  960,
		MinHeight: 640,
		Frameless: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: windowBackground(),
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent:              false,
			WindowIsTranslucent:               false,
			Theme:                             windowTheme(),
			DisableFramelessWindowDecorations: false,
		},
		Mac: &mac.Options{
			TitleBar:             nil, // Completely custom window controls rendered in frontend
			Appearance:           macAppearance(),
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			About: &mac.AboutInfo{
				Title:   appTitle,
				Message: "Tactical Oracle Database Model Context Protocol Bridge\nKyberix Corp.",
			},
		},
	})

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

func runStdioMCP(args []string) error {
	opts, err := parseStdioOptions(args)
	if err != nil {
		return err
	}
	cfg, err := storage.NewConfigManager()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	ora := oracle.NewClientManager()
	aud := audit.NewAuditManager(500)
	if err := aud.EnablePersistence(filepath.Join(cfg.Dir(), "audit")); err != nil {
		fmt.Fprintf(os.Stderr, "dbridge: audit log persistence disabled: %v\n", err)
	}
	server := mcp.NewMCPServer(cfg, ora, aud)
	if opts.codeRoot != "" {
		if err := server.ConfigureCodeRepository(opts.codeRoot); err != nil {
			return err
		}
		defer server.CloseCodeRepository()
	}
	traces, traceErr := attachTraces(server, cfg.Dir())
	if traceErr != nil {
		fmt.Fprintln(os.Stderr, "dbridge: MCP trace storage is unavailable:", traceErr)
	} else {
		defer traces.Close()
	}
	if err := server.SetRequestTimeout(opts.timeout); err != nil {
		return err
	}
	if opts.noSSH {
		server.DisableSSH()
	} else {
		sshMgr := sshbridge.NewManager()
		defer sshMgr.Close()
		server.SetSSHExecutor(sshMgr)
	}
	mem, hard := openKnowledgeServices()
	server.AttachKnowledge(mem, hard)
	defer mem.CloseAll()
	if hard != nil {
		defer hard.Close()
	}
	if opts.inspect {
		if err := server.ConfigureInspection(opts.connectionID); err != nil {
			return err
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if traces != nil {
		done := make(chan struct{})
		go func() {
			defer close(done)
			maintainTraces(ctx, traces)
		}()
		defer func() {
			stop()
			<-done
		}()
	}
	if err := server.RunStdio(ctx); err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("stdio exited with error: %w", err)
	}
	return nil
}
