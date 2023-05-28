-- name: CreateDevice :one
INSERT INTO devices (
        device_uuid,
        device_name,
        device_room_name,
        device_is_monitoring_pm,
        device_is_monitoring_no2,
        device_is_monitoring_o3,
        device_is_monitoring_so2,
        device_is_monitoring_co
    )
VALUES (?, ?, ?, TRUE, TRUE, TRUE, TRUE, TRUE)
RETURNING device_uuid;
-- name: GetDeviceByUUID :one
SELECT device_uuid,
    device_name,
    device_room_name,
    device_is_monitoring_pm,
    device_is_monitoring_no2,
    device_is_monitoring_o3,
    device_is_monitoring_so2,
    device_is_monitoring_co
FROM devices
WHERE device_uuid = ?;
-- name: UpdateDeviceByUUID :exec
UPDATE devices
SET device_name = ?,
    device_room_name = ?,
    device_is_monitoring_pm = ?,
    device_is_monitoring_no2 = ?,
    device_is_monitoring_o3 = ?,
    device_is_monitoring_so2 = ?,
    device_is_monitoring_co = ?
WHERE device_uuid = ?;
-- name: DeleteDeviceByUUID :exec
DELETE FROM devices
WHERE device_uuid = ?;
-- name: CreatePhone :exec
INSERT INTO phones (phone_mac_address, phone_access_token)
VALUES (?, ?);
-- name: GetPhoneByMAC :one
SELECT phone_mac_address,
    phone_access_token
FROM phones
WHERE phone_mac_address = ?;
-- name: UpdatePhoneByMAC :exec
UPDATE phones
SET phone_access_token = ?
WHERE phone_mac_address = ?;
-- name: DeletePhoneByMAC :exec
DELETE FROM phones
WHERE phone_mac_address = ?;
-- name: CreateAirDataPointByUUID :exec
INSERT INTO air (
        air_device_uuid,
        air_particulate_matter,
        air_nitrogen_dioxide,
        air_ozone,
        air_sulfur_dioxide,
        air_carbon_monoxide,
        air_timestamp
    )
VALUES (?, ?, ?, ?, ?, ?, DATETIME('now'));
-- name: GetAirDataPointsByUUID :many
SELECT air_particulate_matter,
    air_nitrogen_dioxide,
    air_ozone,
    air_sulfur_dioxide,
    air_carbon_monoxide,
    air_timestamp
FROM air
WHERE air_device_uuid = ?;
