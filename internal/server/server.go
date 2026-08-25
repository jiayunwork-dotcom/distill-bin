package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"distill-bin/internal/cli"
	"distill-bin/internal/shortcut"
	"distill-bin/internal/stage"
)

type Config struct {
	Addr string
}

func ListenAndServe(cfg Config) error {
	mux := New()
	return http.ListenAndServe(cfg.Addr, mux)
}

func New() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/rate", handleRate)
	mux.HandleFunc("/api/gilliland", handleGilliland)
	mux.HandleFunc("/api/stage", handleStage)
	return mux
}

func FormatAddr(addr string) string {
	port := ParsePort(addr)
	if port == 0 {
		return addr
	}
	return fmt.Sprintf("http://0.0.0.0:%d", port)
}

func ParsePort(addr string) int {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return 0
	}
	p, _ := strconv.Atoi(parts[len(parts)-1])
	return p
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func decodeInput(r *http.Request) (cli.Input, error) {
	var in cli.Input
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		return in, err
	}
	if err := in.Validate(); err != nil {
		return in, err
	}
	return in, nil
}

func writeErr(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func handleRate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	in, err := decodeInput(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	res, err := cli.RunDesign(in)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"distillate":       res.Distillate,
		"bottoms":          res.Bottoms,
		"rmin":             res.RMin,
		"nmin":             res.NMin,
		"reflux":           res.R,
		"stages":           res.Stages,
		"feasible":         res.Feasible,
		"balance_closed":   res.Closed,
		"material_balance": res.Residual,
	})
}

func handleGilliland(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	in, err := decodeInput(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s, err := in.ToShortcut()
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	rmin, err := s.UnderwoodMinReflux()
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	nmin := s.FenskeMinimumStages()
	points := make([]map[string]float64, 0, 5)
	for _, factor := range []float64{1.1, 1.3, 1.5, 2.0, 3.0} {
		rr := rmin * factor
		n := s.GillilandStages(rr, rmin, nmin)
		points = append(points, map[string]float64{"reflux": rr, "stages": n})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"rmin":   rmin,
		"nmin":   nmin,
		"points": points,
	})
}

func handleStage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	in, err := decodeInput(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	v, err := in.ToVLE()
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s, err := in.ToShortcut()
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	rmin, err := s.UnderwoodMinReflux()
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if in.Reflux < rmin {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("reflux below minimum"))
		return
	}
	maxStages := in.MaxStages
	if maxStages <= 0 {
		maxStages = 1000
	}
	step, err := stage.StepOff(v, in.Reflux, in.Distillate, in.Bottoms, in.Q, in.FeedComp, maxStages)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	design, err := shortcut.DesignAtReflux(s, in.Reflux)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"stages":            step.Stages,
		"tray_compositions": step.TrayCompositions,
		"gilliland_stages":  design.N,
		"rmin":              rmin,
	})
}
