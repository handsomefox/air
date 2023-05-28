CREATE TABLE devices (
  device_uuid TEXT PRIMARY KEY,
  device_name TEXT NOT NULL,
  device_room_name TEXT NOT NULL,
  device_is_monitoring_pm BOOLEAN NOT NULL,
  device_is_monitoring_no2 BOOLEAN NOT NULL,
  device_is_monitoring_o3 BOOLEAN NOT NULL,
  device_is_monitoring_so2 BOOLEAN NOT NULL,
  device_is_monitoring_co BOOLEAN NOT NULL
);
CREATE TABLE phones (
  phone_mac_address TEXT PRIMARY KEY,
  phone_access_token TEXT
);
CREATE TABLE air (
  air_id INTEGER PRIMARY KEY AUTOINCREMENT,
  air_device_uuid TEXT NOT NULL,
  air_particulate_matter REAL NOT NULL,
  air_nitrogen_dioxide REAL NOT NULL,
  air_ozone REAL NOT NULL,
  air_sulfur_dioxide REAL NOT NULL,
  air_carbon_monoxide REAL NOT NULL,
  air_timestamp TEXT NOT NULL,
  FOREIGN KEY(air_device_uuid) REFERENCES devices(device_uuid)
);
