import 'package:flutter/material.dart';
import 'package:json_theme/json_theme.dart';

import 'package:flutter/services.dart';

import 'dart:convert';

import 'package:ui/app.dart';

ThemeData? lightTheme;
ThemeData? darkTheme;

void main() async {
  WidgetsFlutterBinding.ensureInitialized();

  var darkThemeStr = await rootBundle.loadString('assets/dark_theme.json');
  var darkThemeJson = jsonDecode(darkThemeStr);
  darkTheme = ThemeDecoder.decodeThemeData(darkThemeJson);

  var lightThemeStr = await rootBundle.loadString('assets/light_theme.json');
  var lightThemeJson = jsonDecode(lightThemeStr);
  lightTheme = ThemeDecoder.decodeThemeData(lightThemeJson);

  runApp(const App());
}
