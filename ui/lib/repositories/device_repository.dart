import 'dart:convert';
import 'dart:io';
import 'package:http/http.dart' as http;
import 'package:logger/logger.dart';
import 'package:ui/models/device.dart';

class HttpDevicesRepository {
  HttpDevicesRepository();
  static final http.Client client = http.Client();
  static final Logger logger = Logger();

  static const String host = 'localhost';
  static const int port = 3001;

  Future<List<ConnectedDevice>> getAllDevices() {
    return _getData(
        uri: Uri(
            scheme: 'http',
            host: host,
            path: '/api/hub/device/all',
            port: port),
        builder: (data) => List<ConnectedDevice>.from(
            data.map((x) => ConnectedDevice.fromJson(x))));
  }

  Future<List<Device>> getConnectedDevices() {
    return _getData(
        uri: Uri(
          scheme: 'http',
          host: host,
          path: '/api/hub/device/connected',
          port: port,
        ),
        builder: (data) =>
            List<Device>.from(data.map((x) => Device.fromJson(x))));
  }

  Future<Device> getDeviceByUUID({required String uuid}) {
    return _getData(
      uri: Uri(
        scheme: 'http',
        host: host,
        path: '/api/hub/device/connected',
        queryParameters: {
          'uuid': uuid,
        },
        port: port,
      ),
      builder: (data) => Device.fromJson(data),
    );
  }

  Future<int> updateDeviceByUUID({
    required String uuid,
    required Device device,
  }) {
    return _postData(
      uri: Uri(
        scheme: 'http',
        host: host,
        path: '/api/hub/device',
        queryParameters: {'uuid': uuid},
        port: port,
      ),
      device: device,
    );
  }

  Future<T> _getData<T>({
    required Uri uri,
    required T Function(dynamic data) builder,
  }) async {
    var response = await client.get(uri);
    var j = json.decode(response.body);
    // logger.i(j);
    return builder(j);
  }

  Future<int> _postData<T>({
    required Uri uri,
    required Device device,
  }) async {
    logger.i(device);
    var response = await client.post(
      uri,
      body: json.encode(device),
      headers: {
        HttpHeaders.contentTypeHeader: 'application/json',
      },
    );
    // logger.i("got response:", response.statusCode);
    return response.statusCode;
  }
}
