import 'dart:convert';
import 'dart:io';
import 'package:http/http.dart' as http;
import 'package:logger/logger.dart';
import 'package:ui/models/air.dart';
import 'package:ui/models/device.dart';

class AirRepository {
  AirRepository();

  static final HttpClient httpclient = HttpClient();
  static final http.Client client = http.Client();
  static final Logger logger = Logger();

  static const String host = 'localhost';
  static const int port = 3001;

  Future<List<Air>> getAllDeviceDataPoints(Device device) {
    return _getData(
      uri: Uri(
        scheme: 'http',
        host: host,
        path: '/api/hub/device/points',
        port: port,
        queryParameters: {'uuid': device.deviceUuid},
      ),
      builder: (data) {
        return List<Air>.from(data.map((x) => Air.fromJson(x)));
      },
    );
  }

  Future<List<Air>> getConnectedDevicesStatus() {
    return _getData(
      uri: Uri(
        scheme: 'http',
        host: host,
        path: '/api/hub/device/total_status',
        port: port,
      ),
      builder: (data) {
        return List<Air>.from(data.map((x) => Air.fromJson(x)));
      },
    );
  }

  Future<T> _getData<T>({
    required Uri uri,
    required T Function(dynamic data) builder,
  }) async {
    var response = await client.get(uri);
    var j = json.decode(response.body);
    return builder(j);
  }
}
