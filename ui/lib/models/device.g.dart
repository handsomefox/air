// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'device.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

_$_Device _$$_DeviceFromJson(Map<String, dynamic> json) => _$_Device(
      deviceUuid: json['device_uuid'] as String,
      deviceName: json['device_name'] as String,
      deviceRoomName: json['device_room_name'] as String,
      deviceIsMonitoringPm: json['device_is_monitoring_pm'] as bool,
      deviceIsMonitoringNo2: json['device_is_monitoring_no2'] as bool,
      deviceIsMonitoringO3: json['device_is_monitoring_o3'] as bool,
      deviceIsMonitoringSo2: json['device_is_monitoring_so2'] as bool,
      deviceIsMonitoringCo: json['device_is_monitoring_co'] as bool,
    );

Map<String, dynamic> _$$_DeviceToJson(_$_Device instance) => <String, dynamic>{
      'device_uuid': instance.deviceUuid,
      'device_name': instance.deviceName,
      'device_room_name': instance.deviceRoomName,
      'device_is_monitoring_pm': instance.deviceIsMonitoringPm,
      'device_is_monitoring_no2': instance.deviceIsMonitoringNo2,
      'device_is_monitoring_o3': instance.deviceIsMonitoringO3,
      'device_is_monitoring_so2': instance.deviceIsMonitoringSo2,
      'device_is_monitoring_co': instance.deviceIsMonitoringCo,
    };

_$_ConnectedDevice _$$_ConnectedDeviceFromJson(Map<String, dynamic> json) =>
    _$_ConnectedDevice(
      device: Device.fromJson(json['device'] as Map<String, dynamic>),
      connected: json['connected'] as bool,
    );

Map<String, dynamic> _$$_ConnectedDeviceToJson(_$_ConnectedDevice instance) =>
    <String, dynamic>{
      'device': instance.device,
      'connected': instance.connected,
    };
