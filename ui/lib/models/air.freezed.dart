// coverage:ignore-file
// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint
// ignore_for_file: unused_element, deprecated_member_use, deprecated_member_use_from_same_package, use_function_type_syntax_for_parameters, unnecessary_const, avoid_init_to_null, invalid_override_different_default_values_named, prefer_expression_function_bodies, annotate_overrides, invalid_annotation_target, unnecessary_question_mark

part of 'air.dart';

// **************************************************************************
// FreezedGenerator
// **************************************************************************

T _$identity<T>(T value) => value;

final _privateConstructorUsedError = UnsupportedError(
    'It seems like you constructed your class using `MyClass._()`. This constructor is only meant to be used by freezed and you are not supposed to need it nor use it.\nPlease check the documentation here for more information: https://github.com/rrousselGit/freezed#custom-getters-and-methods');

Air _$AirFromJson(Map<String, dynamic> json) {
  return _Air.fromJson(json);
}

/// @nodoc
mixin _$Air {
  @JsonKey(name: 'air_particulate_matter')
  double get particulateMatter => throw _privateConstructorUsedError;
  @JsonKey(name: 'air_nitrogen_dioxide')
  double get nitrogenDioxide => throw _privateConstructorUsedError;
  @JsonKey(name: 'air_ozone')
  double get ozone => throw _privateConstructorUsedError;
  @JsonKey(name: 'air_sulfur_dioxide')
  double get sulfurDioxide => throw _privateConstructorUsedError;
  @JsonKey(name: 'air_carbon_monoxide')
  double get carbonMonoxide => throw _privateConstructorUsedError;
  @JsonKey(name: 'air_timestamp')
  DateTime get timestamp => throw _privateConstructorUsedError;

  Map<String, dynamic> toJson() => throw _privateConstructorUsedError;
  @JsonKey(ignore: true)
  $AirCopyWith<Air> get copyWith => throw _privateConstructorUsedError;
}

/// @nodoc
abstract class $AirCopyWith<$Res> {
  factory $AirCopyWith(Air value, $Res Function(Air) then) =
      _$AirCopyWithImpl<$Res, Air>;
  @useResult
  $Res call(
      {@JsonKey(name: 'air_particulate_matter') double particulateMatter,
      @JsonKey(name: 'air_nitrogen_dioxide') double nitrogenDioxide,
      @JsonKey(name: 'air_ozone') double ozone,
      @JsonKey(name: 'air_sulfur_dioxide') double sulfurDioxide,
      @JsonKey(name: 'air_carbon_monoxide') double carbonMonoxide,
      @JsonKey(name: 'air_timestamp') DateTime timestamp});
}

/// @nodoc
class _$AirCopyWithImpl<$Res, $Val extends Air> implements $AirCopyWith<$Res> {
  _$AirCopyWithImpl(this._value, this._then);

  // ignore: unused_field
  final $Val _value;
  // ignore: unused_field
  final $Res Function($Val) _then;

  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? particulateMatter = null,
    Object? nitrogenDioxide = null,
    Object? ozone = null,
    Object? sulfurDioxide = null,
    Object? carbonMonoxide = null,
    Object? timestamp = null,
  }) {
    return _then(_value.copyWith(
      particulateMatter: null == particulateMatter
          ? _value.particulateMatter
          : particulateMatter // ignore: cast_nullable_to_non_nullable
              as double,
      nitrogenDioxide: null == nitrogenDioxide
          ? _value.nitrogenDioxide
          : nitrogenDioxide // ignore: cast_nullable_to_non_nullable
              as double,
      ozone: null == ozone
          ? _value.ozone
          : ozone // ignore: cast_nullable_to_non_nullable
              as double,
      sulfurDioxide: null == sulfurDioxide
          ? _value.sulfurDioxide
          : sulfurDioxide // ignore: cast_nullable_to_non_nullable
              as double,
      carbonMonoxide: null == carbonMonoxide
          ? _value.carbonMonoxide
          : carbonMonoxide // ignore: cast_nullable_to_non_nullable
              as double,
      timestamp: null == timestamp
          ? _value.timestamp
          : timestamp // ignore: cast_nullable_to_non_nullable
              as DateTime,
    ) as $Val);
  }
}

/// @nodoc
abstract class _$$_AirCopyWith<$Res> implements $AirCopyWith<$Res> {
  factory _$$_AirCopyWith(_$_Air value, $Res Function(_$_Air) then) =
      __$$_AirCopyWithImpl<$Res>;
  @override
  @useResult
  $Res call(
      {@JsonKey(name: 'air_particulate_matter') double particulateMatter,
      @JsonKey(name: 'air_nitrogen_dioxide') double nitrogenDioxide,
      @JsonKey(name: 'air_ozone') double ozone,
      @JsonKey(name: 'air_sulfur_dioxide') double sulfurDioxide,
      @JsonKey(name: 'air_carbon_monoxide') double carbonMonoxide,
      @JsonKey(name: 'air_timestamp') DateTime timestamp});
}

/// @nodoc
class __$$_AirCopyWithImpl<$Res> extends _$AirCopyWithImpl<$Res, _$_Air>
    implements _$$_AirCopyWith<$Res> {
  __$$_AirCopyWithImpl(_$_Air _value, $Res Function(_$_Air) _then)
      : super(_value, _then);

  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? particulateMatter = null,
    Object? nitrogenDioxide = null,
    Object? ozone = null,
    Object? sulfurDioxide = null,
    Object? carbonMonoxide = null,
    Object? timestamp = null,
  }) {
    return _then(_$_Air(
      particulateMatter: null == particulateMatter
          ? _value.particulateMatter
          : particulateMatter // ignore: cast_nullable_to_non_nullable
              as double,
      nitrogenDioxide: null == nitrogenDioxide
          ? _value.nitrogenDioxide
          : nitrogenDioxide // ignore: cast_nullable_to_non_nullable
              as double,
      ozone: null == ozone
          ? _value.ozone
          : ozone // ignore: cast_nullable_to_non_nullable
              as double,
      sulfurDioxide: null == sulfurDioxide
          ? _value.sulfurDioxide
          : sulfurDioxide // ignore: cast_nullable_to_non_nullable
              as double,
      carbonMonoxide: null == carbonMonoxide
          ? _value.carbonMonoxide
          : carbonMonoxide // ignore: cast_nullable_to_non_nullable
              as double,
      timestamp: null == timestamp
          ? _value.timestamp
          : timestamp // ignore: cast_nullable_to_non_nullable
              as DateTime,
    ));
  }
}

/// @nodoc
@JsonSerializable()
class _$_Air implements _Air {
  const _$_Air(
      {@JsonKey(name: 'air_particulate_matter') required this.particulateMatter,
      @JsonKey(name: 'air_nitrogen_dioxide') required this.nitrogenDioxide,
      @JsonKey(name: 'air_ozone') required this.ozone,
      @JsonKey(name: 'air_sulfur_dioxide') required this.sulfurDioxide,
      @JsonKey(name: 'air_carbon_monoxide') required this.carbonMonoxide,
      @JsonKey(name: 'air_timestamp') required this.timestamp});

  factory _$_Air.fromJson(Map<String, dynamic> json) => _$$_AirFromJson(json);

  @override
  @JsonKey(name: 'air_particulate_matter')
  final double particulateMatter;
  @override
  @JsonKey(name: 'air_nitrogen_dioxide')
  final double nitrogenDioxide;
  @override
  @JsonKey(name: 'air_ozone')
  final double ozone;
  @override
  @JsonKey(name: 'air_sulfur_dioxide')
  final double sulfurDioxide;
  @override
  @JsonKey(name: 'air_carbon_monoxide')
  final double carbonMonoxide;
  @override
  @JsonKey(name: 'air_timestamp')
  final DateTime timestamp;

  @override
  String toString() {
    return 'Air(particulateMatter: $particulateMatter, nitrogenDioxide: $nitrogenDioxide, ozone: $ozone, sulfurDioxide: $sulfurDioxide, carbonMonoxide: $carbonMonoxide, timestamp: $timestamp)';
  }

  @override
  bool operator ==(dynamic other) {
    return identical(this, other) ||
        (other.runtimeType == runtimeType &&
            other is _$_Air &&
            (identical(other.particulateMatter, particulateMatter) ||
                other.particulateMatter == particulateMatter) &&
            (identical(other.nitrogenDioxide, nitrogenDioxide) ||
                other.nitrogenDioxide == nitrogenDioxide) &&
            (identical(other.ozone, ozone) || other.ozone == ozone) &&
            (identical(other.sulfurDioxide, sulfurDioxide) ||
                other.sulfurDioxide == sulfurDioxide) &&
            (identical(other.carbonMonoxide, carbonMonoxide) ||
                other.carbonMonoxide == carbonMonoxide) &&
            (identical(other.timestamp, timestamp) ||
                other.timestamp == timestamp));
  }

  @JsonKey(ignore: true)
  @override
  int get hashCode => Object.hash(runtimeType, particulateMatter,
      nitrogenDioxide, ozone, sulfurDioxide, carbonMonoxide, timestamp);

  @JsonKey(ignore: true)
  @override
  @pragma('vm:prefer-inline')
  _$$_AirCopyWith<_$_Air> get copyWith =>
      __$$_AirCopyWithImpl<_$_Air>(this, _$identity);

  @override
  Map<String, dynamic> toJson() {
    return _$$_AirToJson(
      this,
    );
  }
}

abstract class _Air implements Air {
  const factory _Air(
      {@JsonKey(name: 'air_particulate_matter')
          required final double particulateMatter,
      @JsonKey(name: 'air_nitrogen_dioxide')
          required final double nitrogenDioxide,
      @JsonKey(name: 'air_ozone')
          required final double ozone,
      @JsonKey(name: 'air_sulfur_dioxide')
          required final double sulfurDioxide,
      @JsonKey(name: 'air_carbon_monoxide')
          required final double carbonMonoxide,
      @JsonKey(name: 'air_timestamp')
          required final DateTime timestamp}) = _$_Air;

  factory _Air.fromJson(Map<String, dynamic> json) = _$_Air.fromJson;

  @override
  @JsonKey(name: 'air_particulate_matter')
  double get particulateMatter;
  @override
  @JsonKey(name: 'air_nitrogen_dioxide')
  double get nitrogenDioxide;
  @override
  @JsonKey(name: 'air_ozone')
  double get ozone;
  @override
  @JsonKey(name: 'air_sulfur_dioxide')
  double get sulfurDioxide;
  @override
  @JsonKey(name: 'air_carbon_monoxide')
  double get carbonMonoxide;
  @override
  @JsonKey(name: 'air_timestamp')
  DateTime get timestamp;
  @override
  @JsonKey(ignore: true)
  _$$_AirCopyWith<_$_Air> get copyWith => throw _privateConstructorUsedError;
}
