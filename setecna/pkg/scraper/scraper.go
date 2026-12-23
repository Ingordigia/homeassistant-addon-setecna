package scraper

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Ingordigia/homeassistant-addon-setecna/models"
	"github.com/Ingordigia/homeassistant-addon-setecna/pkg/mqtt"
	broker "github.com/eclipse/paho.mqtt.golang"
	"golang.org/x/net/html"
	"golang.org/x/net/publicsuffix"
)

const baseURL = "https://s5a.eu"

type htmlMeta struct {
	CsrfToken string `json:"csrf-token"`
}

func extract(resp io.Reader) *htmlMeta {
	z := html.NewTokenizer(resp)

	hm := new(htmlMeta)

	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			return hm
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			if t.Data == `body` {
				return hm
			}
			if t.Data == "meta" {
				csrfToken, ok := extractMetaProperty(t, "csrf-token")
				if ok {
					hm.CsrfToken = csrfToken
				}
			}
		}
	}
}

func extractMetaProperty(t html.Token, prop string) (content string, ok bool) {
	for _, attr := range t.Attr {
		if attr.Key == "name" && attr.Val == prop {
			ok = true
		}

		if attr.Key == "content" {
			content = attr.Val
		}
	}

	return
}

type FlexString string

func (fi *FlexString) UnmarshalJSON(b []byte) error {
	if b[0] == '"' {
		return json.Unmarshal(b, (*string)(fi))
	}
	var i int
	if err := json.Unmarshal(b, &i); err != nil {
		return err
	}
	s := strconv.Itoa(i)
	*fi = FlexString(s)
	return nil
}

type Response struct {
	Status    string `json:"Status"`
	Timestamp string `json:"Timestamp"`
	Latest    string `json:"Latest"`
	Rows      int    `json:"Rows"`
	Data      []struct {
		ID string     `json:"Id"`
		V  FlexString `json:"V"`
	} `json:"Data"`
}

func (r *Response) GetUpdatedValues(systemID string, params models.ParamsMap) (msgs []mqtt.Message) {
	var message mqtt.Message
	for _, sensor := range r.Data {
		if _, ok := params[sensor.ID]; ok {
			if sensor.ID == "LAST_UPDATE" {
				if sensor.V != "" {
					date, err := time.Parse("2006-01-02 15:04:05.000000-07", string(sensor.V))
					if err != nil {
						log.Println(err, ", ignoring")
						continue
					} else {
						message = mqtt.Message{
							Topic:   "homeassistant/sensor/" + systemID + "_LAST_UPDATE",
							Message: date.Format(time.RFC3339),
							Qos:     0,
						}
					}
				} else {
					continue
				}
			} else {
				message = mqtt.Message{
					Topic:   "homeassistant/" + params[sensor.ID].EntityType + "/" + systemID + "_" + sensor.ID,
					Message: string(sensor.V),
					Qos:     0,
				}
			}
			msgs = append(msgs, message)
		}
	}
	return msgs
}

// ErrSession means that the portal answered with something other than data,
// usually the login page: the session has expired or the credentials are wrong.
var ErrSession = errors.New("no valid session on the Setecna portal")

const (
	requestTimeout = 30 * time.Second
	retryDelay     = 30 * time.Second
	maxLoginDelay  = 10 * time.Minute
)

type Scraper struct {
	mu              sync.Mutex // guards client: commands and fetches run concurrently
	client          *http.Client
	user            string
	password        string
	loginURL        string
	fetchUpdatesURL string
	askRefreshURL   string
	pushUpdatesURL  string
	lastFetch       string
	sleep           func(time.Duration)
}

func (s *Scraper) Init(systemID, user, password string) {
	s.init(baseURL, systemID, user, password)
}

func (s *Scraper) init(base, systemID, user, password string) {
	s.user = user
	s.password = password
	s.sleep = time.Sleep
	s.loginURL = base + "/login"
	s.fetchUpdatesURL = base + "/station/" + systemID + "/getres?timestamp="
	s.askRefreshURL = base + "/station/" + systemID + "/askrefresh?connrq=1"
	s.pushUpdatesURL = base + "/station/" + systemID + "/putmprop?statid=" + systemID + "&userid=guest&pcount=1" //&p0=ACS_SET_COMFORT&nb0=400
	s.setClient(&http.Client{Timeout: requestTimeout})
}

func (s *Scraper) setClient(c *http.Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.client = c
}

// get sends a request with the current session and returns the body of a
// successful answer.
func (s *Scraper) get(target string) ([]byte, error) {
	s.mu.Lock()
	client := s.client
	s.mu.Unlock()

	resp, err := client.Get(target)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Without a session the portal redirects to the login page
	if resp.Request.URL.String() == s.loginURL {
		return nil, ErrSession
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return io.ReadAll(resp.Body)
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, ErrSession
	default:
		return nil, fmt.Errorf("unexpected answer from the Setecna portal: %s", resp.Status)
	}
}

func (s *Scraper) push(key string, value string) error {
	_, err := s.get(s.pushUpdatesURL + "&p0=" + url.QueryEscape(key) + "&nb0=" + url.QueryEscape(value))
	return err
}

// Login opens a new session. The portal does not clearly report wrong
// credentials: they show up as ErrSession at the next Fetch.
func (s *Scraper) Login() error {
	jar, err := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	if err != nil {
		return err
	}
	client := &http.Client{Jar: jar, Timeout: requestTimeout}

	// Recover token
	resp, err := client.Get(s.loginURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	meta := extract(resp.Body)

	data := url.Values{}
	data.Set("_token", meta.CsrfToken)
	data.Set("email", s.user)
	data.Set("password", s.password)

	loginResp, err := client.PostForm(s.loginURL, data)
	if err != nil {
		return err
	}
	loginResp.Body.Close()

	s.setClient(client)
	s.lastFetch = "" // ask for the full data set
	return nil
}

func (s *Scraper) AskRefresh() error {
	_, err := s.get(s.askRefreshURL)
	return err
}

// FetchWithRetry returns only when it has valid data. When the session is not
// valid it logs in again: at once the first time, then less and less often, to
// avoid hammering the portal with wrong credentials.
func (s *Scraper) FetchWithRetry() Response {
	var loginDelay time.Duration
	for {
		response, err := s.Fetch()
		if err == nil {
			return response
		}

		if !errors.Is(err, ErrSession) {
			log.Printf("Unable to fetch data from Setecna servers: %v. Try again in %s", err, retryDelay)
			s.sleep(retryDelay)
			continue
		}

		if loginDelay == 0 {
			log.Print("Logging in to Setecna servers")
			loginDelay = retryDelay
		} else {
			log.Printf("Login not accepted: check systemID, username and password. Try again in %s", loginDelay)
			s.sleep(loginDelay)
			if loginDelay *= 2; loginDelay > maxLoginDelay {
				loginDelay = maxLoginDelay
			}
		}
		if err := s.Login(); err != nil {
			log.Print("Unable to login to Setecna servers: ", err)
		}
	}
}

func (s *Scraper) Fetch() (Response, error) {
	body, err := s.get(s.fetchUpdatesURL + url.QueryEscape(s.lastFetch))
	if err != nil {
		return Response{}, err
	}

	var result Response
	if err := json.Unmarshal(body, &result); err != nil {
		return Response{}, fmt.Errorf("%w: %v", ErrSession, err)
	}
	// The first fetch decides which entities exist, so it cannot be empty
	if s.lastFetch == "" && len(result.Data) == 0 {
		return Response{}, errors.New("the Setecna portal returned no data")
	}

	s.lastFetch = result.Timestamp

	result.Data = append(result.Data, struct {
		ID string     "json:\"Id\""
		V  FlexString "json:\"V\""
	}{
		ID: "LAST_UPDATE",
		V:  FlexString(result.Latest),
	})

	return result, nil
}

func (s *Scraper) Change(systemID string) broker.MessageHandler {
	return func(client broker.Client, msg broker.Message) {
		// A retained command is an old one: never replay it
		if msg.Retained() {
			return
		}
		key := strings.Split(msg.Topic(), "/")[2]
		if strings.HasPrefix(key, systemID) {
			key = strings.TrimPrefix(key, systemID+"_")
			log.Printf("Changing %s to %s\n", key, string(msg.Payload()))
			if err := s.push(key, string(msg.Payload())); err != nil {
				log.Printf("Unable to change %s: %v\n", key, err)
			}
		} else {
			log.Printf("Received a message for another systemID: %s, ignoring\n", systemID)
		}

	}
}
