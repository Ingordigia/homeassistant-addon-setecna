package scraper

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// portal simulates the Setecna portal: without a session it redirects to /login.
type portal struct {
	*httptest.Server
	session  string // valid session
	password string
	logins   int
	status   int // status of putmprop
	pushed   map[string]string
	params   int // number of putmprop parameters
	body     string
}

func newPortal(t *testing.T) (*portal, *Scraper) {
	p := &portal{password: "good", status: http.StatusOK, body: `{"Timestamp":"T1","Latest":"L","Data":[{"Id":"Z1_TEMP","V":215}]}`}
	mux := http.NewServeMux()
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			p.logins++
			if r.FormValue("password") == p.password && r.FormValue("_token") == "TOKEN" {
				p.session = fmt.Sprint("S", p.logins)
				http.SetCookie(w, &http.Cookie{Name: "session", Value: p.session, Path: "/"})
				http.Redirect(w, r, "/home", http.StatusFound)
				return
			}
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		fmt.Fprint(w, `<html><head><meta name="csrf-token" content="TOKEN"></head><body></body></html>`)
	})
	mux.HandleFunc("/home", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("/station/ID/", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("session"); err != nil || c.Value != p.session {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		if r.URL.Path == "/station/ID/putmprop" {
			p.params = len(r.URL.Query())
			p.pushed = map[string]string{r.URL.Query().Get("p0"): r.URL.Query().Get("nb0")}
			w.WriteHeader(p.status)
			return
		}
		fmt.Fprint(w, p.body)
	})
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)

	s := new(Scraper)
	s.init(p.URL, "ID", "user", "good")
	s.sleep = func(time.Duration) { t.Error("unexpected wait") }
	return p, s
}

func TestLoginAgainWhenSessionExpires(t *testing.T) {
	p, s := newPortal(t)
	s.FetchWithRetry()
	if p.logins != 1 || s.lastFetch != "T1" {
		t.Fatalf("logins = %d, lastFetch = %q", p.logins, s.lastFetch)
	}
	s.FetchWithRetry()
	if p.logins != 1 {
		t.Fatalf("logged in again with a valid session")
	}

	p.session = "expired"
	if r := s.FetchWithRetry(); p.logins != 2 || len(r.Data) != 2 {
		t.Fatalf("logins = %d, data = %v", p.logins, r.Data)
	}
}

func TestWrongCredentialsSlowDown(t *testing.T) {
	p, s := newPortal(t)
	p.password = "changed"
	var waits []time.Duration
	s.sleep = func(d time.Duration) {
		waits = append(waits, d)
		if len(waits) == 7 {
			p.password = "good"
		}
	}
	s.FetchWithRetry()
	if waits[0] != retryDelay || waits[1] != 2*retryDelay || waits[6] != maxLoginDelay {
		t.Errorf("waits = %v", waits)
	}
}

func TestInvalidAnswers(t *testing.T) {
	p, s := newPortal(t)
	s.FetchWithRetry()
	p.body = "<html>"
	if _, err := s.Fetch(); !errors.Is(err, ErrSession) {
		t.Errorf("HTML page: err = %v", err)
	}
	p.body = `{"Data":[]}`
	if _, err := s.Fetch(); err != nil {
		t.Errorf("no changes: err = %v", err)
	}
	s.lastFetch = ""
	if _, err := s.Fetch(); err == nil {
		t.Error("empty first fetch accepted")
	}
}

func TestPush(t *testing.T) {
	p, s := newPortal(t)
	s.FetchWithRetry()
	if err := s.push("ACS_SET_COMFORT", "400"); err != nil || p.pushed["ACS_SET_COMFORT"] != "400" {
		t.Errorf("err = %v, pushed = %v", err, p.pushed)
	}
	if err := s.push("K", "400&p1=OTHER&nb1=1"); err != nil || p.params != 5 {
		t.Errorf("value not escaped: err = %v, %d parameters", err, p.params)
	}
	p.status = http.StatusInternalServerError
	if s.push("K", "1") == nil {
		t.Error("server error not reported")
	}
	p.session = "expired"
	if err := s.push("K", "1"); !errors.Is(err, ErrSession) {
		t.Errorf("expired session: err = %v", err)
	}
	p.Close()
	if s.push("K", "1") == nil {
		t.Error("network error not reported")
	}
}
