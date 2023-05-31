import 'dart:convert';
import 'dart:io';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:http/http.dart' as http;

class HttpDevicesRepository {
  final http.Client client;
  HttpDevicesRepository({required this.client});
}
