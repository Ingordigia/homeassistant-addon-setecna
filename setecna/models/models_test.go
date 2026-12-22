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
