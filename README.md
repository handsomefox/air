# Air

This is a theoretical system used for monitoring air quality index / air status / various particles in the air. The data-collecting device is emulated using Go code.

Air is a system consisting of three main components:

1. Device Emulation - a component that emulates a device equipped with various sensors that are used for monitoring the air status and exposes and API to request the data device collects. The Device API has swagger endoint (/swagger/) and an auto-generated OpenAPI spec.
2. Hub - a component that represents centralized hub used for data aggregation from any amount of sensors, storing it inside a database (currently planning to use SQLite) and exposing an API allowing to get the data and various statistics about the air.
3. UI - A Cross-Platform GUI application written using Flutter and Dart that allows a comfortable interaction with the Hub API.

Current progress

- [x] Device code
- [x] Hub code
- [x] Automatic handshake between devices and the hub
- [ ] Authentication
- [ ] Device - Admin panel (?)
- [ ] Hub - Admin panel: Configuration, Auth Token Generation, Password management, See Connected Devices, Configure connected devices, etc.
- [ ] Docker Container running multiple devices that are exposed to the hub (?)
- [ ] UI code
