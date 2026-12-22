package models

type Number struct {
	CommandTemplate string `json:"command_template"`
	CommandTopic    string `json:"command_topic"`
	Device          struct {
		Manufacturer string   `json:"manufacturer"`
		Model        string   `json:"model"`
		Name         string   `json:"name"`
		Identifiers  []string `json:"identifiers"`
	} `json:"device"`
	AvailabilityTopic string  `json:"availability_topic"`
	DeviceClass       string  `json:"device_class,omitempty"`
	EntityCategory    string  `json:"entity_category"`
	Min               float64 `json:"min"`
	Max               float64 `json:"max"`
	Mode              string  `json:"mode"`
	Name              string  `json:"name"`
	StateTopic        string  `json:"state_topic"`
	Step              float64 `json:"step"`
	UniqueID          string  `json:"unique_id"`
	UnitOfMeasurement string  `json:"unit_of_measurement"`
	ValueTemplate     string  `json:"value_template"`
}

func (n *Number) Init(systemID, sensorID string, attributes Attributes) {
	n.CommandTemplate = attributes.CommandTemplate
	n.CommandTopic = "homeassistant/" + attributes.EntityType + "/" + systemID + "_" + sensorID + "/set"
	n.Device.Manufacturer = "Setecna"
	n.Device.Model = "REG system"
	n.Device.Name = systemID
	n.Device.Identifiers = []string{systemID}
	n.AvailabilityTopic = AvailabilityTopic(systemID)
	n.DeviceClass = attributes.DeviceClass
	n.EntityCategory = "config"
	n.Min = attributes.Min
	n.Max = attributes.Max
	n.Mode = "slider"
	n.Name = attributes.Name
	n.StateTopic = "homeassistant/" + attributes.EntityType + "/" + systemID + "_" + sensorID
	n.Step = attributes.Step
	n.UniqueID = systemID + "_" + sensorID
	n.UnitOfMeasurement = attributes.UnitOfMeasurement
	n.ValueTemplate = attributes.ValueTemplate
}
