// ignore_for_file: invalid_annotation_target, non_constant_identifier_names

import 'package:freezed_annotation/freezed_annotation.dart';

part 'air.freezed.dart';
part 'air.g.dart';

@freezed
class Air with _$Air {
  factory Air.fromJson(Map<String, Object?> json) => _$AirFromJson(json);
  const factory Air({
    @JsonKey(name: 'air_particulate_matter') required double particulateMatter,
    @JsonKey(name: 'air_nitrogen_dioxide') required double nitrogenDioxide,
    @JsonKey(name: 'air_ozone') required double ozone,
    @JsonKey(name: 'air_sulfur_dioxide') required double sulfurDioxide,
    @JsonKey(name: 'air_carbon_monoxide') required double carbonMonoxide,
    @JsonKey(name: 'air_timestamp') required DateTime timestamp,
  }) = _Air;
}
