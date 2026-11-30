package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	defaultAddr  = "127.0.0.1:8080"
	readTimeout  = 15 * time.Second
	writeTimeout = 15 * time.Second
	idleTimeout  = 60 * time.Second
	shutdownTime = 5 * time.Second
	maxBodySize  = 1 << 20 // 1 МиБ
)

func main() {
	addr := flag.String("addr", defaultAddr, "адрес и порт HTTP-сервера")
	allow := flag.String("allow", "127.0.0.1, ::1", "белый список IP-адресов и подсетей через запятую")
	flag.Parse()

	wl, err := newWhitelist(*allow)
	if err != nil {
		log.Fatalf("белый список: %v", err)
	}

	logger := log.New(os.Stdout, "", log.LstdFlags)

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		logger.Fatalf("не удалось открыть порт: %v", err)
	}

	srv := &http.Server{
		Handler:           newHandler(wl, logger),
		ReadHeaderTimeout: readTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTime)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	logger.Printf("HTTP-сервер запущен на http://%s", ln.Addr())
	logger.Printf("белый список: %s", wl)

	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatalf("сервер остановлен с ошибкой: %v", err)
	}
	logger.Print("сервер остановлен")
}

type server struct {
	wl     *whitelist
	logger *log.Logger
}

func newHandler(wl *whitelist, logger *log.Logger) http.Handler {
	s := &server{wl: wl, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("POST /echo", s.handleEcho)

	return s.loggingMiddleware(s.whitelistMiddleware(mux))
}

// whitelistMiddleware не пропускает запросы с IP, которых нет в белом списке.
func (s *server) whitelistMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.wl.allowed(r.RemoteAddr) {
			s.logger.Printf("отклонён %s: IP отсутствует в белом списке", r.RemoteAddr)
			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "доступ запрещён: IP отсутствует в белом списке",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		s.logger.Printf("%s %s %s -> %d (%s)",
			r.RemoteAddr, r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (s *server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": "lab1-http",
		"status":  "ok",
		"endpoints": map[string]string{
			"GET /health": "проверка доступности",
			"POST /echo":  "вернуть отправленное сообщение",
		},
	})
}

func (s *server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) handleEcho(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodySize+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "не удалось прочитать тело запроса"})
		return
	}
	if len(body) > maxBodySize {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "тело запроса слишком большое"})
		return
	}

	msg := strings.TrimSpace(string(body))
	if msg == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "пустое сообщение"})
		return
	}

	s.logger.Printf("сообщение от %s: %s", r.RemoteAddr, msg)

	writeJSON(w, http.StatusOK, map[string]string{
		"message": msg,
		"remote":  r.RemoteAddr,
		"server":  r.Host,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
