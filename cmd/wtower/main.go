package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"wyoloservice2_tower/pkg/client"
	"wyoloservice2_tower/pkg/config"
	"wyoloservice2_tower/pkg/state"
)

//go:embed embed_overlay.bin
var embeddedOverlay []byte

func ensureOverlayBinary(stateDir string) (string, error) {
	if len(embeddedOverlay) == 0 {
		return "", nil
	}
	sum := sha256.Sum256(embeddedOverlay)
	tag := hex.EncodeToString(sum[:8])
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	binPath := filepath.Join(stateDir, fmt.Sprintf("wtower-overlay-%s%s", tag, ext))
	if _, err := os.Stat(binPath); err == nil {
		return binPath, nil
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(binPath, embeddedOverlay, 0o755); err != nil {
		return "", err
	}
	return binPath, nil
}

func main() {
	headless := flag.Bool("headless", false, "Run wtower daemon without launching graphical overlay")
	portOverride := flag.Int("port", 0, "Override local wtower HTTP/WS port")
	flag.Parse()

	stateDir, err := config.Dir()
	if err != nil {
		log.Fatalf("resolve state dir: %v", err)
	}
	cfgPath := filepath.Join(stateDir, "tower.json")
	cfg, _ := config.LoadFromPath(cfgPath)
	if *portOverride > 0 {
		cfg.TowerPort = *portOverride
	}

	_ = os.MkdirAll(stateDir, 0o700)
	pidPath := filepath.Join(stateDir, "tower.pid")
	_ = os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0o600)
	defer os.Remove(pidPath)

	nf := client.NewNeuralForgeClient(cfg.BaseControlURL())
	mgr := state.NewManager(cfg, stateDir)
	srv := NewTowerServer(mgr, nf, cfgPath, cfg)

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.TowerPort)
	httpSrv := &http.Server{Addr: addr, Handler: srv.Handler()}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Background poller updating cluster health and active studies every 2.5s.
	go func() {
		mgr.RefreshOnce(ctx)
		ticker := time.NewTicker(2500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				mgr.RefreshOnce(ctx)
			}
		}
	}()

	var overlayCmd *exec.Cmd
	if !*headless {
		if ovPath, err := ensureOverlayBinary(stateDir); err == nil && ovPath != "" {
			overlayCmd = exec.Command(ovPath, "--ws", fmt.Sprintf("ws://%s/ws", addr), "--api", fmt.Sprintf("http://%s", addr))
			if err := overlayCmd.Start(); err != nil {
				log.Printf("overlay launch warning: %v", err)
			}
		}
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		select {
		case <-sigCh:
		case <-srv.shutdownCh:
		}
		cancel()
		if overlayCmd != nil && overlayCmd.Process != nil {
			_ = overlayCmd.Process.Kill()
		}
		shCtx, shCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer shCancel()
		_ = httpSrv.Shutdown(shCtx)
	}()

	log.Printf("NeuralForge Tower daemon listening on http://%s", addr)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
