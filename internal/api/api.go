// Package api serves the hub's latest counter values to the scripts that run
// on the clock (scripts/counter.ax). It is optional: when the hub is down the
// scripts fetch the same data by themselves.
//
//	GET /api/v1/metrics       → {"now":1760650000,"metrics":{"github_followers":{"value":794,"updatedAt":1760649000},...}}
//	GET /api/v1/metrics/{key} → {"value":794,"age":60}
//
// The scripts read the per-key route: a tiny answer, and the age is computed
// here, so a skew between the hub's and the clock's time does not matter.
// Times are Unix seconds. The scripts keep their own daily delta and
// milestones, so only raw values are served.
//
// With a clock configured, it also switches the ON AIR screen (scripts/onair.ax):
//
//	GET  /api/v1/mode              → {"onair":true}
//	POST /api/v1/mode?onair=false  → {"onair":false}
//
// Changing the mode is a POST, so a browser or a link preview opening the URL
// does not switch the clock.
package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/marcopollivier/project.awtrix/internal/state"
)

type Metric struct {
	Value     int64 `json:"value"`
	UpdatedAt int64 `json:"updatedAt"`
}

type Metrics struct {
	Now     int64             `json:"now"`
	Metrics map[string]Metric `json:"metrics"`
}

// Mode reads and switches the clock's ON AIR screen.
type Mode interface {
	OnAir(ctx context.Context) (bool, error)
	SetOnAir(ctx context.Context, on bool) error
}

// Handler serves the metrics, and the mode routes when mode is not nil (a hub
// without device.url has no clock to switch).
func Handler(st *state.Store, now func() time.Time, mode Mode) http.Handler {
	mux := http.NewServeMux()
	if mode != nil {
		mux.HandleFunc("GET /api/v1/mode", func(w http.ResponseWriter, r *http.Request) {
			on, err := mode.OnAir(r.Context())
			if err != nil {
				writeError(w, http.StatusBadGateway, "clock: "+err.Error())
				return
			}
			writeJSON(w, map[string]bool{"onair": on})
		})
		mux.HandleFunc("POST /api/v1/mode", func(w http.ResponseWriter, r *http.Request) {
			on, err := strconv.ParseBool(r.URL.Query().Get("onair"))
			if err != nil {
				writeError(w, http.StatusBadRequest, "onair must be true or false")
				return
			}
			if err := mode.SetOnAir(r.Context(), on); err != nil {
				writeError(w, http.StatusBadGateway, "clock: "+err.Error())
				return
			}
			writeJSON(w, map[string]bool{"onair": on})
		})
	}
	mux.HandleFunc("GET /api/v1/metrics", func(w http.ResponseWriter, r *http.Request) {
		out := Metrics{Now: now().Unix(), Metrics: map[string]Metric{}}
		st.View(func(d *state.Data) {
			for key, c := range d.Counters {
				out.Metrics[key] = Metric{Value: c.Value, UpdatedAt: c.UpdatedAt.Unix()}
			}
		})
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("GET /api/v1/metrics/{key}", func(w http.ResponseWriter, r *http.Request) {
		var (
			c  state.Counter
			ok bool
		)
		st.View(func(d *state.Data) {
			if p := d.Counters[r.PathValue("key")]; p != nil {
				c, ok = *p, true
			}
		})
		w.Header().Set("Content-Type", "application/json")
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"unknown metric"}`))
			return
		}
		age := max(0, int64(now().Sub(c.UpdatedAt).Seconds()))
		json.NewEncoder(w).Encode(map[string]int64{"value": c.Value, "age": age})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
