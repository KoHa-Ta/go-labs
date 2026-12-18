// Задания 4 и 5: HTTP-сервер, маршрутизация, middleware логирования.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// ---------- Middleware ----------

type Middleware func(http.Handler) http.Handler

// statusRecorder запоминает код ответа, чтобы его можно было залогировать.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logging логирует метод, URL и время выполнения запроса.
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s -> %d (%v)", r.Method, r.URL, rec.status, time.Since(start))
	})
}

// chain применяет middleware по порядку: первый в списке — самый внешний.
func chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// ---------- Обработчики ----------

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Привет! Это HTTP-сервер на Go.")
}

func helloNameHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Привет, %s!\n", r.PathValue("name"))
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"time": time.Now().Format(time.RFC3339)})
}

func dataHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // не более 1 МБ

	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "некорректный JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	pretty, _ := json.MarshalIndent(payload, "", "  ")
	fmt.Printf("Получен JSON:\n%s\n", pretty)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func main() {
	mux := http.NewServeMux()
	// Go 1.22+: метод и путь указываются прямо в шаблоне.
	mux.HandleFunc("GET /hello", helloHandler)
	mux.HandleFunc("GET /hello/{name}", helloNameHandler)
	mux.HandleFunc("GET /time", timeHandler)
	mux.HandleFunc("POST /data", dataHandler)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      chain(mux, logging),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Println("HTTP-сервер слушает :8080")
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
	log.Println("сервер остановлен")
}
