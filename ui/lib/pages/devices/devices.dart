import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class Devices extends ConsumerStatefulWidget {
  const Devices({super.key});

  @override
  ConsumerState<ConsumerStatefulWidget> createState() => _DevicesState();
}

class _DevicesState extends ConsumerState<Devices> {
  @override
  Widget build(BuildContext context) {
    return Container(
      color: Colors.green,
      alignment: Alignment.center,
      child: const Text('Page 2'),
    );
  }
}
