// ignore_for_file: invalid_annotation_target, non_constant_identifier_names

import 'package:freezed_annotation/freezed_annotation.dart';

part 'device.freezed.dart';
part 'device.g.dart';

@freezed
class Device with _$Device {
  const factory Device({
    @JsonKey(name: 'device_uuid') required String deviceUuid,
    @JsonKey(name: 'device_name') required String deviceName,
    @JsonKey(name: 'device_room_name') required String deviceRoomName,
    @JsonKey(name: 'device_is_monitoring_pm')
    required bool deviceIsMonitoringPm,
    @JsonKey(name: 'device_is_monitoring_no2')
    required bool deviceIsMonitoringNo2,
    @JsonKey(name: 'device_is_monitoring_o3')
    required bool deviceIsMonitoringO3,
    @JsonKey(name: 'device_is_monitoring_so2')
    required bool deviceIsMonitoringSo2,
    @JsonKey(name: 'device_is_monitoring_co')
    required bool deviceIsMonitoringCo,
  }) = _Device;

  factory Device.fromJson(Map<String, Object?> json) => _$DeviceFromJson(json);
}

@freezed
class ConnectedDevice with _$ConnectedDevice {
  const factory ConnectedDevice({
    @JsonKey(name: 'device') required Device device,
    @JsonKey(name: 'connected') required bool connected,
  }) = _ConnectedDevice;

  factory ConnectedDevice.fromJson(Map<String, Object?> json) =>
      _$ConnectedDeviceFromJson(json);
}
