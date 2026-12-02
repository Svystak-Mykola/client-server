package metrics

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"time"
)

type Snapshot struct {
	Time       string  `json:"time"`
	Goroutines int     `json:"goroutines"`
	AllocMB    float64 `json:"alloc_mb"`
}

func Read() Snapshot {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return Snapshot{time.Now().Format(time.RFC3339), runtime.NumGoroutine(), float64(m.Alloc) / 1048576}
}

func Stream(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	log.Printf("[SSE] Підключено клієнта: %s", r.RemoteAddr)
	defer log.Printf("[SSE] Клієнт %s відключився; ресурси звільнено", r.RemoteAddr)
	t := time.NewTicker(time.Second)
	defer t.Stop()
	f.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-t.C:
			b, err := json.Marshal(Read())
			if err != nil {
				return
			}
			if _, err = fmt.Fprintf(w, "data: %s\n\n", b); err != nil {
				return
			}
			f.Flush()
		}
	}
}
