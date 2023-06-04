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
-- name: GetAllDevices :many
SELECT device_uuid,
    device_name,
    device_room_name,
    device_is_monitoring_pm,
    device_is_monitoring_no2,
    device_is_monitoring_o3,
    device_is_monitoring_so2,
    device_is_monitoring_co
FROM devices;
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
VALUES (?, ?, ?, ?, ?, ?, ?);
-- name: GetAirDataPointsByUUID :many
SELECT air_particulate_matter,
    air_nitrogen_dioxide,
    air_ozone,
    air_sulfur_dioxide,
    air_carbon_monoxide,
    air_timestamp
FROM air
WHERE air_device_uuid = ?;
-- name: GetAvgAirDataPointsByUUID :one
SELECT AVG(air_particulate_matter) as air_particulate_matter_average,
    AVG(air_nitrogen_dioxide) as air_nitrogen_dioxide_average,
    AVG(air_ozone) as air_ozone_average,
    AVG(air_sulfur_dioxide) as air_sulfur_dioxide_average,
    AVG(air_carbon_monoxide) as air_carbon_monoxide_average
FROM air
WHERE air_device_uuid = ?;
-- name: GetSumPMByUUID :one
SELECT SUM(air_particulate_matter) as air_particulate_matter_sum
FROM air
WHERE air_device_uuid = ?;
-- name: GetSumNO2ByUUID :one
SELECT SUM(air_nitrogen_dioxide) as air_nitrogen_dioxide_sum
FROM air
WHERE air_device_uuid = ?;
-- name: GetSumO3ByUUID :one
SELECT SUM(air_ozone) as air_ozone_sum
FROM air
WHERE air_device_uuid = ?;
-- name: GetSumSO2ByUUID :one
SELECT SUM(air_sulfur_dioxide) as air_sulfur_dioxide_sum
FROM air
WHERE air_device_uuid = ?;
-- name: GetSumCOByUUID :one
SELECT SUM(air_carbon_monoxide) as air_carbon_monoxide_sum
FROM air
WHERE air_device_uuid = ?;
-- name: GetInDateRangeAirDataPointsByUUID :many
SELECT air_particulate_matter,
    air_nitrogen_dioxide,
    air_ozone,
    air_sulfur_dioxide,
    air_carbon_monoxide,
    air_timestamp
FROM air
WHERE air_device_uuid = ?
    AND air_timestamp BETWEEN DATE(?) AND DATE(?);
-- name: GetInDateRangeAvgAirDataPointsByUUID :one
SELECT AVG(air_particulate_matter) as air_particulate_matter_average,
    AVG(air_nitrogen_dioxide) as air_nitrogen_dioxide_average,
    AVG(air_ozone) as air_ozone_average,
    AVG(air_sulfur_dioxide) as air_sulfur_dioxide_average,
    AVG(air_carbon_monoxide) as air_carbon_monoxide_average
FROM air
WHERE air_device_uuid = ?
    AND air_timestamp BETWEEN DATE(?) AND DATE(?);
-- name: GetInDateRangeSumPMByUUID :one
SELECT SUM(air_particulate_matter) as air_particulate_matter_sum
FROM air
WHERE air_device_uuid = ?
    AND air_timestamp BETWEEN DATE(?) AND DATE(?);
-- name: GetInDateRangeSumNO2ByUUID :one
SELECT SUM(air_nitrogen_dioxide) as air_nitrogen_dioxide_sum
FROM air
WHERE air_device_uuid = ?
    AND air_timestamp BETWEEN DATE(?) AND DATE(?);
-- name: GetInDateRangeSumO3ByUUID :one
SELECT SUM(air_ozone) as air_ozone_sum
FROM air
WHERE air_device_uuid = ?
    AND air_timestamp BETWEEN DATE(?) AND DATE(?);
-- name: GetInDateRangeSumSO2ByUUID :one
SELECT SUM(air_sulfur_dioxide) as air_sulfur_dioxide_sum
FROM air
WHERE air_device_uuid = ?
    AND air_timestamp BETWEEN DATE(?) AND DATE(?);
-- name: GetInDateRangeSumCOByUUID :one
SELECT SUM(air_carbon_monoxide) as air_carbon_monoxide_sum
FROM air
WHERE air_device_uuid = ?
    AND air_timestamp BETWEEN DATE(?) AND DATE(?);
-- name: GetCurrentAirQualityIndexByUUID :one
SELECT air_particulate_matter * 60 * 24 as particulate_matter_ug_m3_at_24_hours,
    air_nitrogen_dioxide * 60 as nitrogen_dioxide_ppb_at_1_hour,
    air_ozone * 60 * 24 * 60 * 8 / 1000 as ozone_ppm_at_8_hours,
    air_sulfur_dioxide * 60 as sulfur_dioxide_ppb_at_1_hour,
    air_carbon_monoxide * 60 * 8 / 1000 as carbon_monoxide_ppm_at_8_hours,
    air_timestamp
FROM air
WHERE air_device_uuid = ?
ORDER BY column DESC
LIMIT 1;
-- name: GetCurrentPointByUUID :one
SELECT air_particulate_matter,
    air_nitrogen_dioxide,
    air_ozone,
    air_sulfur_dioxide,
    air_carbon_monoxide,
    air_timestamp
FROM air
WHERE air_device_uuid = ?
ORDER BY air_timestamp DESC
LIMIT 1;
-- name: GetAvgAirQualityIndexByUUID :one
SELECT AVG(air_particulate_matter) * 60 * 24 as particulate_matter_ug_m3_at_24_hours,
    AVG(air_nitrogen_dioxide) * 60 as nitrogen_dioxide_ppb_at_1_hour,
    AVG(air_ozone) * 60 * 24 * 60 * 8 / 1000 as ozone_ppm_at_8_hours,
    AVG(air_sulfur_dioxide) * 60 as sulfur_dioxide_ppb_at_1_hour,
    AVG(air_carbon_monoxide) * 60 * 8 / 1000 as carbon_monoxide_ppm_at_8_hours
FROM air
WHERE air_device_uuid = ?;
-- name: GetMinAirQualityIndexByUUID :one
SELECT MIN(air_particulate_matter) * 60 * 24 as particulate_matter_ug_m3_at_24_hours,
    MIN(air_nitrogen_dioxide) * 60 as nitrogen_dioxide_ppb_at_1_hour,
    MIN(air_ozone) * 60 * 24 * 60 * 8 / 1000 as ozone_ppm_at_8_hours,
    MIN(air_sulfur_dioxide) * 60 as sulfur_dioxide_ppb_at_1_hour,
    MIN(air_carbon_monoxide) * 60 * 8 / 1000 as carbon_monoxide_ppm_at_8_hours
FROM air
WHERE air_device_uuid = ?;
-- name: GetMaxAirQualityIndexByUUID :one
SELECT MAX(air_particulate_matter) * 60 * 24 as particulate_matter_ug_m3_at_24_hours,
    MAX(air_nitrogen_dioxide) * 60 as nitrogen_dioxide_ppb_at_1_hour,
    MAX(air_ozone) * 60 * 24 * 60 * 8 / 1000 as ozone_ppm_at_8_hours,
    MAX(air_sulfur_dioxide) * 60 as sulfur_dioxide_ppb_at_1_hour,
    MAX(air_carbon_monoxide) * 60 * 8 / 1000 as carbon_monoxide_ppm_at_8_hours
FROM air
WHERE air_device_uuid = ?;
