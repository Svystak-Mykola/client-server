package handler

import (
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"io"
	"log"
	"net"
	"net/http"
	"practice4/internal/domain"
	"practice4/internal/repository"
	"strings"
	"sync/atomic"
	"time"
)

type API struct {
	repo     repository.DeviceRepository
	sequence atomic.Uint64
}
type input struct {
	Name      string `json:"name"`
	IPAddress string `json:"ip_address"`
	Type      string `json:"type"`
	Status    string `json:"status"`
}

func New(repo repository.DeviceRepository) http.Handler {
	a := &API{repo: repo}
	r := chi.NewRouter()
	r.Use(requestLog)
	r.Route("/api/v1/devices", func(r chi.Router) {
		r.Get("/", a.list)
		r.Post("/", a.create)
		r.Route("/{id}", func(r chi.Router) { r.Get("/", a.get); r.Put("/", a.update); r.Delete("/", a.remove) })
	})
	return r
}
func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(recorder, r)
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		status := recorder.Status()
		if status == 0 {
			status = http.StatusOK
		}
		log.Printf("%s | %s %s | %d %s | %s", host, r.Method, r.URL.RequestURI(), status, http.StatusText(status), time.Since(start))
	})
}
func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
func missing(w http.ResponseWriter) { http.Error(w, "Device not found", http.StatusNotFound) }
func readInput(w http.ResponseWriter, r *http.Request) (domain.Device, bool) {
	var v input
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if dec.Decode(&v) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "Invalid JSON", 400)
		return domain.Device{}, false
	}
	v.Name = strings.TrimSpace(v.Name)
	v.IPAddress = strings.TrimSpace(v.IPAddress)
	v.Type = strings.TrimSpace(v.Type)
	if v.Name == "" || v.Type == "" || net.ParseIP(v.IPAddress) == nil {
		http.Error(w, "Valid name, ip_address and type are required", 400)
		return domain.Device{}, false
	}
	if v.Status == "" {
		v.Status = "offline"
	}
	if v.Status != "online" && v.Status != "offline" {
		http.Error(w, "Invalid device status", 400)
		return domain.Device{}, false
	}
	return domain.Device{Name: v.Name, IPAddress: v.IPAddress, Type: v.Type, Status: v.Status, UpdatedAt: time.Now().UTC()}, true
}
func (a *API) list(w http.ResponseWriter, r *http.Request) { send(w, 200, a.repo.GetAll()) }
func (a *API) get(w http.ResponseWriter, r *http.Request) {
	d, ok := a.repo.GetByID(chi.URLParam(r, "id"))
	if !ok {
		missing(w)
		return
	}
	send(w, 200, d)
}
func (a *API) create(w http.ResponseWriter, r *http.Request) {
	d, ok := readInput(w, r)
	if !ok {
		return
	}
	d.ID = fmt.Sprintf("dev-%03d", a.sequence.Add(1))
	if err := a.repo.Create(d); err != nil {
		http.Error(w, "Could not create device", 500)
		return
	}
	w.Header().Set("Location", "/api/v1/devices/"+d.ID)
	send(w, 201, d)
}
func (a *API) update(w http.ResponseWriter, r *http.Request) {
	d, ok := readInput(w, r)
	if !ok {
		return
	}
	d.ID = chi.URLParam(r, "id")
	if !a.repo.Update(d.ID, d) {
		missing(w)
		return
	}
	send(w, 200, d)
}
func (a *API) remove(w http.ResponseWriter, r *http.Request) {
	if !a.repo.Delete(chi.URLParam(r, "id")) {
		missing(w)
		return
	}
	w.WriteHeader(204)
}
