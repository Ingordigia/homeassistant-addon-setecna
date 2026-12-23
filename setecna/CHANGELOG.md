<!-- https://developers.home-assistant.io/docs/add-ons/presentation#keeping-a-changelog -->

## 1.3.1

- Fix commands lost while the add-on is starting: the entities now stay unavailable until it is ready to receive them
- **Check your automations**: since 1.3.0 the entities become unavailable when the add-on stops, and available again when it starts. Automations triggered by any state change of these entities also run in these cases. See the documentation for how to avoid it

## 1.3.0

- Log in again when the session on the Setecna portal expires. Previously the values stopped updating until a restart (thanks to @djalvin79)
- Keep entities and values after a restart of Home Assistant or of the MQTT broker (thanks to @fileman)
- Show the entities as unavailable when the add-on is not running (thanks to @fileman)
- Stop with a clear message when no MQTT broker is available, use the port provided by Home Assistant and allow setting a different broker (thanks to @fileman)
- Fix commands ignored after a reconnection to the MQTT broker
- Fix the add-on stopping when a command fails because of a network error
- Fix the add-on hanging when the Setecna portal does not answer
- Fix hundreds of unused entities created when the login fails
- Remove the entities of zones and devices that are no longer active

## 1.2.0

- **BREAKING CHANGE**: Drop support for the 32-bit architectures (armhf, armv7, i386), no longer supported by Home Assistant. Only aarch64 and amd64 are available from this version
- Fix negative temperatures, previously shown as values around 6550 °C
- Fix fan flow rates, previously sent to the REG system 100 times higher than requested
- Fix the documentation of the Readonly option: the meaning of ON and OFF was swapped
- Build with Go 1.27 on the Home Assistant base image 3.23

## 1.1.1

- Bump home-assistant/builder from 2024.08.1 to 2024.08.2
- Bump actions/checkout from 4.1.7 to 4.2.1
- Bump frenck/action-addon-linter from 2.15 to 2.17
- Bump actions/checkout from 4.2.1 to 4.2.2
- Bump frenck/action-addon-linter from 2.17 to 2.18
- Add network capability to make this run on HA Supervised on Debian 12

## 1.1.0

- Add MTx_MODE as a sensor and MTx_FORCING as a selector to HomeAssistant
- **BREAKING CHANGE**: Change how a zone is considered active, now the plugin check if Zx_SENSOR_CHN != 0 instead of Zx_TEMP != 32769 (aligned with the web interface logic)

## 1.0.1

- Fixes decimals in command template for climate entities

## 1.0.0

- Initial release
