package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"esp32mq-backend/internal/config"
	"esp32mq-backend/internal/httpapi"
	mqttclient "esp32mq-backend/internal/mqtt"
	"esp32mq-backend/internal/store"
	"esp32mq-backend/internal/ws"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database failed: %v", err)
	}
	defer st.Close()

	if err := st.InitSchema(ctx, "sql/init.sql"); err != nil {
		log.Fatalf("init schema failed: %v", err)
	}
	if err := st.SeedRBAC(ctx); err != nil {
		log.Fatalf("seed rbac failed: %v", err)
	}
	log.Println("database schema & rbac ready")

	hub := ws.NewHub()
	mc := mqttclient.New(cfg, st, hub)
	if err := mc.Connect(); err != nil {
		// 不阻断 HTTP 启动，paho 会后台自动重连
		log.Printf("MQTT initial connect failed (will auto-retry): %v", err)
	}
	defer mc.Disconnect()

	// 定时检测设备离线状态与指令 ACK 超时
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				now := time.Now().UTC()

				offlineCutoff := now.Add(-cfg.DeviceOfflineTimeout)
				affected, err := st.MarkOfflineDevices(ctx, offlineCutoff)
				if err != nil {
					log.Printf("mark offline error: %v", err)
				} else if affected > 0 {
					hub.Broadcast("devices_updated", map[string]interface{}{"offline_marked": affected})
				}

				cmdCutoff := now.Add(-cfg.CommandAckTimeout)
				timedOut, err := st.MarkTimedOutCommands(ctx, cmdCutoff)
				if err != nil {
					log.Printf("mark timeout commands error: %v", err)
				} else {
					for _, rec := range timedOut {
						hub.Broadcast("command_ack", rec)
					}
				}
			}
		}
	}()

	router := httpapi.NewRouter(st, mc, hub, cfg.JWTSecret, time.Duration(cfg.JWTExpireHours)*time.Hour)
	srv := &http.Server{
		Addr:    cfg.HTTPPort,
		Handler: router,
	}

	go func() {
		log.Printf("HTTP server listening on %s", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}
