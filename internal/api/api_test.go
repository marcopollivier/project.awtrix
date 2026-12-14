package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/marcopollivier/project.awtrix/internal/state"
)

func TestMetrics(t *testing.T) {
	st, _ := state.Open(filepath.Join(t.TempDir(), "state.json"))
	at := time.Unix(1760649000, 0)
	st.Update(func(d *state.Data) {
		d.Counters["github_followers"] = &state.Counter{Value: 794, UpdatedAt: at, Day: "2026-10-16", DayStart: 790}
	})
	h := Handler(st, func() time.Time { return at.Add(time.Minute) }, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/metrics", nil))
	want := `{"now":1760649060,"metrics":{"github_followers":{"value":794,"updatedAt":1760649000}}}` + "\n"
	if rec.Code != 200 || rec.Body.String() != want {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content type %q", ct)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/metrics/github_followers", nil))
	if want := `{"age":60,"value":794}` + "\n"; rec.Code != 200 || rec.Body.String() != want {
		t.Fatalf("one metric: %d %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/metrics/nope", nil))
	if rec.Code != 404 {
		t.Fatalf("unknown metric: %d", rec.Code)
	}
}

type fakeMode struct {
	on   bool
	sets int
	err  error
}

func (f *fakeMode) OnAir(context.Context) (bool, error) { return f.on, f.err }

func (f *fakeMode) SetOnAir(_ context.Context, on bool) error {
	if f.err != nil {
		return f.err
	}
	f.on = on
	f.sets++
	return nil
}

func TestMode(t *testing.T) {
	st, _ := state.Open(filepath.Join(t.TempDir(), "state.json"))
	m := &fakeMode{}
	h := Handler(st, time.Now, m)
	call := func(method, target string) (int, string) { return serve(h, method, target) }

	if code, body := call("POST", "/api/v1/mode?onair=true"); code != 200 || body != `{"onair":true}`+"\n" || !m.on {
		t.Fatalf("switch on: %d %s (on=%v)", code, body, m.on)
	}
	if code, body := call("GET", "/api/v1/mode"); code != 200 || body != `{"onair":true}`+"\n" {
		t.Fatalf("read: %d %s", code, body)
	}
	// GET never switches, even with the query of a POST.
	if call("GET", "/api/v1/mode?onair=false"); !m.on || m.sets != 1 {
		t.Fatalf("GET switched the mode: on=%v sets=%d", m.on, m.sets)
	}
	for _, q := range []string{"", "?onair=talvez"} {
		if code, _ := call("POST", "/api/v1/mode"+q); code != 400 || m.sets != 1 {
			t.Fatalf("POST %q: %d, sets=%d", q, code, m.sets)
		}
	}
	m.err = errors.New("offline")
	if code, body := call("POST", "/api/v1/mode?onair=false"); code != 502 || body != `{"error":"clock: offline"}`+"\n" {
		t.Fatalf("clock down: %d %s", code, body)
	}

	// Without a clock there are no mode routes.
	if code, _ := serve(Handler(st, time.Now, nil), "GET", "/api/v1/mode"); code != 404 {
		t.Fatalf("no clock: %d", code)
	}
}

func serve(h http.Handler, method, target string) (int, string) {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec.Code, rec.Body.String()
}
