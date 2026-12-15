package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"runtime"
	"strings"
	"syscall"
	"time"

	"liuyao/internal/api"
	"liuyao/web"
)

func main() {
	protocol := strings.ToLower(strings.TrimSpace(getEnv("PROTOCOL", "http")))
	if protocol != "http" && protocol != "https" {
		log.Fatalf("无效的 PROTOCOL 环境变量: %q（仅支持 http 或 https）", protocol)
	}

	defaultPort := "8080"
	if protocol == "https" {
		defaultPort = "8443"
	}
	port := strings.TrimSpace(getEnv("PORT", defaultPort))
	listenAddr := strings.TrimSpace(os.Getenv("LISTEN_ADDR"))
	if listenAddr == "" {
		listenAddr = ":" + port
	}

	certFile := strings.TrimSpace(os.Getenv("SSL_CERT_FILE"))
	keyFile := strings.TrimSpace(os.Getenv("SSL_KEY_FILE"))
	if protocol == "https" {
		if certFile == "" || keyFile == "" {
			log.Fatal("启用 HTTPS 时必须通过环境变量提供 SSL_CERT_FILE 与 SSL_KEY_FILE 文件路径")
		}
		if _, err := os.Stat(certFile); err != nil {
			log.Fatalf("无法读取 SSL_CERT_FILE (%s): %v", certFile, err)
		}
		if _, err := os.Stat(keyFile); err != nil {
			log.Fatalf("无法读取 SSL_KEY_FILE (%s): %v", keyFile, err)
		}
	}

	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	distFS, err := web.DistFS()
	if err != nil {
		log.Fatalf("加载内嵌前端资源失败: %v", err)
	}
	mux.Handle("/", spaHandler(distFS))

	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	if protocol == "https" {
		srv.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("监听地址 %s 失败: %v", listenAddr, err)
	}

	displayURL := buildDisplayURL(protocol, listenAddr)
	log.Printf("六爻排盘应用已启动 [%s] -> %s", strings.ToUpper(protocol), displayURL)

	if shouldAutoOpenBrowser() {
		go func() {
			time.Sleep(350 * time.Millisecond)
			openBrowser(displayURL)
		}()
	}

	go func() {
		var serveErr error
		if protocol == "https" {
			serveErr = srv.ServeTLS(ln, certFile, keyFile)
		} else {
			serveErr = srv.Serve(ln)
		}
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			log.Fatalf("服务运行异常: %v", serveErr)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("收到退出信号，正在优雅关闭服务...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func spaHandler(distFS fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(distFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if cleanPath == "" || cleanPath == "." {
			cleanPath = "index.html"
		}
		if f, err := distFS.Open(cleanPath); err == nil {
			_ = f.Close()
			if strings.HasPrefix(cleanPath, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			fileServer.ServeHTTP(w, r)
			return
		}
		// Fallback to index.html for SPA routes
		data, err := fs.ReadFile(distFS, "index.html")
		if err != nil {
			http.Error(w, "index.html not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(data)
	})
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func buildDisplayURL(protocol, listenAddr string) string {
	host, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return fmt.Sprintf("%s://localhost%s", protocol, listenAddr)
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return fmt.Sprintf("%s://%s:%s", protocol, host, port)
}

func shouldAutoOpenBrowser() bool {
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("AUTO_OPEN_BROWSER"))); v != "" {
		return v == "true" || v == "1" || v == "yes"
	}
	// Disable auto-open inside containers
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return false
	}
	return false
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
