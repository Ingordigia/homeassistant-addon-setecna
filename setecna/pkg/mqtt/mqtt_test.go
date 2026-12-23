package mqtt

import (
	"net"
	"testing"
	"time"

	MQTT "github.com/eclipse/paho.mqtt.golang"
	"github.com/eclipse/paho.mqtt.golang/packets"
)

type event struct {
	conn   int
	packet packets.ControlPacket
}

// fakeBroker accepts connections and reports what it receives.
func fakeBroker(t *testing.T) (port string, events chan event, conns chan net.Conn) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	events, conns = make(chan event, 50), make(chan net.Conn, 5)
	go func() {
		for n := 1; ; n++ {
			c, err := l.Accept()
			if err != nil {
				return
			}
			conns <- c
			go func(n int) {
				for {
					p, err := packets.ReadPacket(c)
					if err != nil {
						return
					}
					switch x := p.(type) {
					case *packets.ConnectPacket:
						packets.NewControlPacket(packets.Connack).Write(c)
					case *packets.SubscribePacket:
						a := packets.NewControlPacket(packets.Suback).(*packets.SubackPacket)
						a.MessageID, a.ReturnCodes = x.MessageID, []byte{0}
						a.Write(c)
					case *packets.PublishPacket:
						if x.Qos == 1 {
							a := packets.NewControlPacket(packets.Puback).(*packets.PubackPacket)
							a.MessageID = x.MessageID
							a.Write(c)
						}
					}
					events <- event{n, p}
				}
			}(n)
		}
	}()
	_, port, _ = net.SplitHostPort(l.Addr().String())
	return port, events, conns
}

// waitFor skips the events that do not match, so the order of the calls matters.
func waitFor(t *testing.T, events chan event, what string, match func(event) bool) {
	t.Helper()
	timeout := time.After(10 * time.Second)
	for {
		select {
		case e := <-events:
			if match(e) {
				return
			}
		case <-timeout:
			t.Fatal("timeout waiting for ", what)
		}
	}
}

func TestAvailabilityAndReconnection(t *testing.T) {
	port, events, conns := fakeBroker(t)
	s := new(MqttServer)
	if err := s.Connect("127.0.0.1", port, "", "", "status"); err != nil {
		t.Fatal(err)
	}
	published := func(conn int, topic, payload string) func(event) bool {
		return func(e event) bool {
			p, ok := e.packet.(*packets.PublishPacket)
			return ok && e.conn == conn && p.Retain && p.TopicName == topic && string(p.Payload) == payload
		}
	}
	subscribed := func(conn int) func(event) bool {
		return func(e event) bool {
			_, ok := e.packet.(*packets.SubscribePacket)
			return ok && e.conn == conn
		}
	}
	waitFor(t, events, "last will", func(e event) bool {
		p, ok := e.packet.(*packets.ConnectPacket)
		return ok && p.WillRetain && p.WillTopic == "status" && string(p.WillMessage) == offline
	})
	// "online" must always follow the subscription, or commands get lost
	waitFor(t, events, "offline while starting", published(1, "status", offline))
	s.ListenForChange("homeassistant/+/+/set", func(MQTT.Client, MQTT.Message) {})
	s.SetReady()
	waitFor(t, events, "subscription", subscribed(1))
	waitFor(t, events, "online", published(1, "status", online))

	(<-conns).Close()
	waitFor(t, events, "subscription after reconnection", subscribed(2))
	waitFor(t, events, "online after reconnection", published(2, "status", online))

	s.Publish(Message{Topic: "state", Message: "1"})
	waitFor(t, events, "retained state", published(2, "state", "1"))
	s.Disconnect()
	waitFor(t, events, "offline", published(2, "status", offline))
}

func TestConnectError(t *testing.T) {
	if new(MqttServer).Connect("127.0.0.1", "1", "", "", "status") == nil {
		t.Error("connection error not reported")
	}
}
