<!-- https://developers.home-assistant.io/docs/add-ons/presentation#keeping-a-changelog -->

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
