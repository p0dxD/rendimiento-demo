// rendimiento-demo es una página pequeña para probar rendimiento.ai desde cero.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var (
	version = "dev" // al construir, la confirmación (GIT_SHA)
	started = time.Now()
	visitas atomic.Int64
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="es-MX"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>rendimiento-demo</title>
<style>
  :root { --fondo: #fdf6e9; --texto: #2b2118; --suave: #7a6a5a; --cempasuchil: #f29f05; --grana: #b3261e; --tarjeta: #fffdf8; }
  @media (prefers-color-scheme: dark) { :root { --fondo: #14110f; --texto: #f3ece2; --suave: #b3a597; --tarjeta: #1f1a16; } }
  * { box-sizing: border-box; }
  body { margin: 0; min-height: 100vh; display: grid; place-items: center; padding: 16px;
         font-family: system-ui, sans-serif; background: var(--fondo); color: var(--texto); }
  .picado { position: fixed; top: 0; left: 0; right: 0; height: 14px;
            background: repeating-linear-gradient(90deg, var(--grana) 0 40px, var(--cempasuchil) 40px 80px, #2f6f9f 80px 120px, #d6457f 120px 160px); }
  main { max-width: 520px; width: 100%; text-align: center; background: var(--tarjeta); border-radius: 18px;
         padding: 32px 24px; box-shadow: 0 10px 30px rgb(0 0 0 / .08); }
  h1 { font-size: 2.2rem; margin: 12px 0 6px; }
  p { color: var(--suave); margin: 6px 0; }
  code { background: rgb(242 159 5 / .15); padding: 2px 8px; border-radius: 6px; color: var(--texto); }
  .foca { width: 120px; height: auto; display: inline-block; animation: nadar 2.4s ease-in-out infinite; }
  @keyframes nadar { 0%, 100% { transform: translateY(0) rotate(-8deg); } 50% { transform: translateY(-12px) rotate(8deg); } }
  @media (prefers-reduced-motion: reduce) { .foca { animation: none; } }
</style></head>
<body><div class="picado" aria-hidden="true"></div>
<main>
  <svg class="foca" aria-hidden="true" viewBox="0 0 120 80" width="120" height="80" xmlns="http://www.w3.org/2000/svg">
    <path d="M8 62 C4 40 22 22 46 22 C54 8 76 6 84 20 C100 22 114 34 112 50 C110 66 90 72 64 72 C40 72 14 74 8 62 Z" fill="#8c9aa8"/>
    <path d="M30 64 C40 72 70 74 96 68 C80 76 44 78 30 64 Z" fill="#b8c3cd"/>
    <path d="M96 56 C108 56 118 66 114 74 C106 70 98 66 96 56 Z" fill="#6f7d8b"/>
    <ellipse cx="78" cy="38" rx="14" ry="11" fill="#c9d2da"/>
    <circle cx="70" cy="30" r="3.5" fill="#1b1b1b"/>
    <circle cx="69" cy="29" r="1.1" fill="#fff"/>
    <ellipse cx="86" cy="36" rx="4" ry="3" fill="#1b1b1b"/>
    <path d="M80 42 Q84 46 90 42" stroke="#1b1b1b" stroke-width="1.5" fill="none" stroke-linecap="round"/>
    <path d="M78 38 h-14 M78 41 l-13 4 M80 35 l-12 -4" stroke="#fff" stroke-width="1" stroke-linecap="round"/>
  </svg>
  <h1>{{.Saludo}}</h1>
  <p>Desplegada por <b>rendimiento</b> · versión <code>{{.Version}}</code></p>
  <p>servidor <code>{{.Host}}</code> · encendida hace {{.Encendida}} · visita n.º {{.Visitas}}</p>
</main></body></html>`))

// hace dice cuánto lleva encendida, como lo diría una persona: «45 s»,
// «3 min», «2 h 5 min», «3 días».
func hace(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%d s", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d h %d min", int(d.Hours()), int(d.Minutes())%60)
	default:
		return fmt.Sprintf("%d días", int(d.Hours()/24))
	}
}

func saludo() string {
	if s := os.Getenv("SALUDO"); s != "" {
		return s
	}
	return "¡Hola soy abi!"
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		_, tramo := tracer.Start(r.Context(), "pintar-pagina")
		defer tramo.End()
		host, _ := os.Hostname()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = page.Execute(w, map[string]any{
			"Saludo":    saludo(),
			"Version":   version,
			"Host":      host,
			"Encendida": hace(time.Since(started)),
			"Visitas":   visitas.Add(1),
		})
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /api/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"saludo": saludo(), "version": version})
	})
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	defer startTracing(context.Background())(context.Background())
	log.Printf("rendimiento-demo %s escuchando en :%s", version, port)
	srv := &http.Server{Addr: ":" + port, Handler: traced(handler()), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
