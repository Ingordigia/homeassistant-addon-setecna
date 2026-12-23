package models

import "testing"

// params returns the writable catalogue for a system with every device present.
func params() ParamsMap {
	m := make(ParamsMap)
	m.AddEnabledParams(map[string]string{}, false)
	return m
}

func TestNumberUsesCatalogueCommandTemplate(t *testing.T) {
	want := map[string]string{
		"D1_SPEED_LOW":    "{{ (value / 10) | int }}",
		"ACS_SET_COMFORT": "{{ (value * 10) | int }}",
	}
	m := params()
	for key, template := range want {
		var n Number
		n.Init("SYSTEM", key, m[key])
		if n.CommandTemplate != template {
			t.Errorf("%s: got %q, want %q", key, n.CommandTemplate, template)
		}
	}
	for key, a := range m {
		if a.EntityType == "number" && a.CommandTemplate == "" {
			t.Errorf("%s: number without a command template", key)
		}
	}
}

func TestTemperaturesAreSigned(t *testing.T) {
	for key, a := range params() {
		if a.DeviceClass == "temperature" && a.ValueTemplate != TemperatureTemplate {
			t.Errorf("%s: unexpected value template %q", key, a.ValueTemplate)
		}
	}
}

func TestStaleEntities(t *testing.T) {
	from := map[string]string{}
	for key := range params() {
		from[key] = "1"
	}
	from["Z2_SENSOR_CHN"] = "0"
	m := make(ParamsMap)
	m.AddEnabledParams(from, false)

	stale := map[Entity]int{}
	for _, e := range m.Stale() {
		stale[e]++
		if m[e.Key].EntityType == e.Type {
			t.Errorf("%v is enabled", e)
		}
		if stale[e] > 1 {
			t.Errorf("%v is listed twice", e)
		}
	}
	for _, e := range []Entity{
		{"sensor", "Z2_TEMP"},          // inactive zone
		{"number", "Z2_SET_CW"},        // inactive zone
		{"sensor", "Z1_SET_CW"},        // read-only variant of an active zone
		{"sensor", "Z2_FORCING"},       // read-only variant of an inactive zone
		{"binary_sensor", "Z2_OUTPUT"}, // inactive zone
	} {
		if stale[e] != 1 {
			t.Errorf("%v is not removed", e)
		}
	}
}
