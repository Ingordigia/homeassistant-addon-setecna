package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ingordigia/homeassistant-addon-setecna/models"
	"github.com/Ingordigia/homeassistant-addon-setecna/pkg/helpers"
	"github.com/Ingordigia/homeassistant-addon-setecna/pkg/homeassistant"
	"github.com/Ingordigia/homeassistant-addon-setecna/pkg/mqtt"
	"github.com/Ingordigia/homeassistant-addon-setecna/pkg/scraper"
)

var systemID string = os.Getenv("REG_SYSTEM_ID")
var username string = os.Getenv("REG_USER")
var password string = os.Getenv("REG_PASSWORD")

var mqttHost string = os.Getenv("MQTT_HOST")
var mqttPort string = os.Getenv("MQTT_PORT")
var mqttUser string = os.Getenv("MQTT_USER")
var mqttPassword string = os.Getenv("MQTT_PASSWORD")

var advInt, isReadonly bool

func main() {

	var err error
	advInt, err = helpers.GetenvBool("ADV_INT")
	if err != nil {
		log.Println("adv_int parameter non specified, default is false")
		advInt = false
	}
	isReadonly, err = helpers.GetenvBool("READONLY")
	if err != nil {
		log.Println("readonly parameter non specified, default is true")
		isReadonly = true
	}

	if mqttPort == "" {
		mqttPort = "1883"
	}

	mqttServer := new(mqtt.MqttServer)
	err = mqttServer.Connect(mqttHost, mqttPort, mqttUser, mqttPassword, models.AvailabilityTopic(systemID))
	if err != nil {
		log.Fatalf("Unable to connect to the MQTT broker %s:%s: %v", mqttHost, mqttPort, err)
	}

	scraper := new(scraper.Scraper)
	scraper.Init(systemID, username, password)

	go do(mqttServer, scraper)

	quitChannel := make(chan os.Signal, 1)
	signal.Notify(quitChannel, syscall.SIGINT, syscall.SIGTERM)
	<-quitChannel
	//time for cleanup before exit
	mqttServer.Disconnect()
	log.Println("Service stopped")
}

func do(m *mqtt.MqttServer, s *scraper.Scraper) {

	var message []byte
	var err error
	var sensor = new(models.Sensor)
	var number = new(models.Number)
	var selection = new(models.Select)
	var binarySensor = new(models.BinarySensor)

	// FETCH DATA FROM SETECNA SERVERS
	response := s.FetchWithRetry()
	log.Print("Connected to remote Setecna servers")
	log.Print("Start creating entities in Home Assistant")

	responseMap := make(map[string]string)
	for _, num := range response.Data {
		responseMap[num.ID] = string(num.V)
	}

	params := make(models.ParamsMap)
	params.AddEnabledParams(responseMap, isReadonly)

	// REMOVE UNDESIRED ENTITIES FROM HA
	// Discovery messages are retained: whatever is not removed here stays forever
	removeMessages := homeassistant.RemoveClimates(responseMap, systemID, advInt && !isReadonly)
	for _, entity := range params.Stale() {
		removeMessages = append(removeMessages, mqtt.Message{
			Topic: "homeassistant/" + entity.Type + "/" + systemID + "_" + entity.Key + "/config",
		})
	}
	m.BatchPublish(removeMessages, 10)

	// CREATE CLIMATE
	if advInt && !isReadonly {
		m.BatchPublish(homeassistant.CreateClimates(responseMap, systemID), 100)
	}

	// CREATE OR UPDATE HA ENTITIES
	for paramKey, paramAttributes := range params {
		// if _, ok := responseMap[paramKey]; ok { // Removed because LAST_UPDATE is not part of responseMap, maby I should add it and re-enable this check
		switch paramAttributes.EntityType {
		case "sensor":
			sensor.Init(systemID, paramKey, paramAttributes)
			message, err = json.Marshal(sensor)
			if err != nil {
				log.Println(err)
				return
			}
		case "number":
			number.Init(systemID, paramKey, paramAttributes)
			message, err = json.Marshal(number)
			if err != nil {
				log.Println(err)
				return
			}
		case "select":
			selection.Init(systemID, paramKey, paramAttributes)
			message, err = json.Marshal(selection)
			if err != nil {
				log.Println(err)
				return
			}
		case "binary_sensor":
			binarySensor.Init(systemID, paramKey, paramAttributes)
			message, err = json.Marshal(binarySensor)
			if err != nil {
				log.Println(err)
				return
			}
		}
		configMessage := mqtt.Message{
			Topic:   "homeassistant/" + paramAttributes.EntityType + "/" + systemID + "_" + paramKey + "/config",
			Message: string(message),
			Qos:     0,
		}
		m.Publish(configMessage)
		time.Sleep(time.Millisecond * 100)
		// }
	}

	// START LISTENING FOR CHANGE
	if !isReadonly {
		m.ListenForChange("homeassistant/+/+/set", s.Change(systemID))
	}
	m.SetReady()

	// WAITING FOR HA TO CREATE ALL ENTITIES
	time.Sleep(time.Second * 1)

	log.Print("Entities created, starting main loop of data synchronization with Home Assistant")

	// START MAIN LOOP
	for {
		messages := response.GetUpdatedValues(systemID, params)
		m.BatchPublish(messages, 100)
		time.Sleep(time.Second * 10)
		if err := s.AskRefresh(); err != nil {
			log.Print("Unable to ask for a refresh: ", err)
		}
		time.Sleep(time.Second * 20)
		response = s.FetchWithRetry()
	}
}
