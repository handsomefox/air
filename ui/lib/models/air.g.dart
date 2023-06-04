// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'air.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

_$_Air _$$_AirFromJson(Map<String, dynamic> json) => _$_Air(
      particulateMatter: (json['air_particulate_matter'] as num).toDouble(),
      nitrogenDioxide: (json['air_nitrogen_dioxide'] as num).toDouble(),
      ozone: (json['air_ozone'] as num).toDouble(),
      sulfurDioxide: (json['air_sulfur_dioxide'] as num).toDouble(),
      carbonMonoxide: (json['air_carbon_monoxide'] as num).toDouble(),
      timestamp: DateTime.parse(json['air_timestamp'] as String),
    );

Map<String, dynamic> _$$_AirToJson(_$_Air instance) => <String, dynamic>{
      'air_particulate_matter': instance.particulateMatter,
      'air_nitrogen_dioxide': instance.nitrogenDioxide,
      'air_ozone': instance.ozone,
      'air_sulfur_dioxide': instance.sulfurDioxide,
      'air_carbon_monoxide': instance.carbonMonoxide,
      'air_timestamp': instance.timestamp.toIso8601String(),
    };
