# DISCLAIMER

This add-on is developed by reverse engineering the Setecna web-interface and is not officially supported by the Setecna team, use it with caution.

# Home Assistant Add-on: Setecna add-on

## Why this addon

This add-on is meant to integrate your REG based thermal power plant in Home Assistant.

It's a web based integration, so your system needs to have access to the internet in order to comunicate with Setecna servers first.

## Prerequisites

Before you can use this add-on you need to:
1. Install and start an MQTT broker (the Mosquitto broker is recommended)
1. Enable and configure the MQTT integration

*The Setecna add-on automatically connects to the Mosquitto broker installed in your Home Assistant instance. To use a different broker, set the MQTT parameters below.*

## How to use


Once installed use the "configuration" tab to insert the following informations:

### Required parameters
- SystemID ( find it once logged to the Setecna web-interface )
- Username
- Password

### Optional parameters
- Readonly:
    - `ON` = All parameters will be created in HA as `sensors` or `binary_sensors`, disabling any possible interactions beetween Home Assistant and your REG system.
    - `OFF` (default) = Configuration parameters that you can change from Setecna web-interface will be created as `numbers` and `selects` inside Home Assistant, enabling you to control your system inside Home Assistant
- Advanced integration:
    - `ON` = The addon will match Home Assistant's built-in `climate` entities with the REG system's zones. It requires Readonly to be `OFF`.
    - `OFF` = Home Assistant's built-in entities will not be created by the add-on (advanced users can still create them in their homeassistant's configuration.yaml)
- MQTT host, port, user and password: set them only if you use a broker that Home Assistant does not provide to the add-ons. The port is 1883 by default.

## Automations

When the add-on stops, its entities become `unavailable`; when it starts again, they return one at a time. An automation triggered by any state change also runs in these cases, and may read zones that are not available yet.

To avoid it, wait for the state to be stable and continue only if all the values are valid:

```yaml
triggers:
  - trigger: state
    entity_id:
      - climate.zone_1
      - climate.zone_2
    to: null
    for: "00:01:00"
conditions:
  - condition: state
    entity_id:
      - climate.zone_1
      - climate.zone_2
    state: ["off", "heat", "cool"]
```

## Uninstall

Entities are stored in the MQTT broker, so they remain in Home Assistant after the add-on is removed. To delete them, open the MQTT integration, select the device named after your SystemID and delete it.
