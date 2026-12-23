package mqtt

import (
	"log"
	"sync"
	"time"

	MQTT "github.com/eclipse/paho.mqtt.golang"
)

type Message struct {
	Topic   string `json:"topic"`
	Message string `json:"message"`
	Qos     int    `json:"qos"`
}

type Messages []Message

const (
	online  = "online"
	offline = "offline"
)

type MqttServer struct {
	client            MQTT.Client
	availabilityTopic string

	mu            sync.Mutex
	ready         bool
	subscriptions map[string]MQTT.MessageHandler
}

// Connect opens the connection to the broker. The availability topic stays
// "offline" until SetReady, and goes back to "offline" with Disconnect or, if the
// add-on dies, through the broker itself (Last Will).
func (s *MqttServer) Connect(host, port, user, password, availabilityTopic string) error {
	s.availabilityTopic = availabilityTopic
	s.subscriptions = make(map[string]MQTT.MessageHandler)

	opts := MQTT.NewClientOptions()
	opts.AddBroker("tcp://" + host + ":" + port)
	opts.SetUsername(user)
	opts.SetPassword(password)
	opts.SetClientID("SetecnaScraperAddon")
	opts.SetWill(availabilityTopic, offline, 1, true)
	opts.SetOnConnectHandler(s.onConnect)
	opts.SetConnectionLostHandler(func(_ MQTT.Client, err error) {
		log.Print("Connection to the MQTT broker lost, reconnecting: ", err)
	})

	s.client = MQTT.NewClient(opts)
	token := s.client.Connect()
	token.Wait()
	return token.Error()
}

// onConnect runs at every connection. The broker forgets the subscriptions when
// the connection drops, so they must be restored here.
func (s *MqttServer) onConnect(client MQTT.Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Subscriptions first: once "online", Home Assistant can send commands
	for topic, handler := range s.subscriptions {
		s.subscribe(client, topic, handler)
	}
	s.publishAvailability(client)
}

// SetReady declares the add-on available. Call it after ListenForChange: the
// commands sent before the subscription are lost.
func (s *MqttServer) SetReady() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ready = true
	s.publishAvailability(s.client)
}

func (s *MqttServer) publishAvailability(client MQTT.Client) {
	status := offline
	if s.ready {
		status = online
	}
	// QoS 0: in Paho, publishing with QoS 1 in onConnect races with the session resume
	client.Publish(s.availabilityTopic, 0, true, status)
}

func (s *MqttServer) subscribe(client MQTT.Client, topic string, handler MQTT.MessageHandler) {
	token := client.Subscribe(topic, 0, handler)
	go func() {
		if token.Wait() && token.Error() != nil {
			log.Printf("Unable to subscribe to %s: %v", topic, token.Error())
		}
	}()
}

func (s *MqttServer) Disconnect() {
	s.client.Publish(s.availabilityTopic, 1, true, offline).WaitTimeout(2 * time.Second)
	s.client.Disconnect(250)
}

func (s *MqttServer) BatchPublish(u Messages, delay int64) {
	for _, m := range u {
		s.Publish(m)
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}
}

// Publish sends a retained message, so that Home Assistant recovers entities and
// values after a restart. An empty message removes the retained one.
func (s *MqttServer) Publish(m Message) {
	token := s.client.Publish(m.Topic, byte(m.Qos), true, m.Message)
	token.Wait()
}

func (s *MqttServer) ListenForChange(topic string, handlerFunction MQTT.MessageHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscriptions[topic] = handlerFunction
	s.subscribe(s.client, topic, handlerFunction)
}
