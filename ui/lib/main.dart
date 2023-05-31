import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:json_theme/json_theme.dart';

import 'package:flutter/services.dart';
import 'dart:convert';

import 'app.dart';

ThemeData? lightTheme;
ThemeData? darkTheme;

void main() async {
  WidgetsFlutterBinding.ensureInitialized();

  final darkThemeStr = await rootBundle.loadString('assets/dark_theme.json');
  final darkThemeJson = jsonDecode(darkThemeStr);
  darkTheme = ThemeDecoder.decodeThemeData(darkThemeJson);

  final lightThemeStr = await rootBundle.loadString('assets/light_theme.json');
  final lightThemeJson = jsonDecode(lightThemeStr);
  lightTheme = ThemeDecoder.decodeThemeData(lightThemeJson);

  runApp(const ProviderScope(child: App()));
}
