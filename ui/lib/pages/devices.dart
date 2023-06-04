import 'package:flutter/material.dart';
import 'package:ui/pages/device_info_board.dart';
import 'package:ui/models/device.dart';
import 'package:ui/repositories/air_data_repository.dart';
import 'package:ui/repositories/device_repository.dart';

class Devices extends StatefulWidget {
  const Devices({super.key});

  @override
  State<StatefulWidget> createState() => _DevicesState();
}

class _DevicesState extends State<Devices> {
  static final AirRepository _airRepository = AirRepository();

  @override
  Widget build(BuildContext context) {
    return StreamBuilder<List<ConnectedDevice>>(
      stream: Stream.fromFuture(HttpDevicesRepository().getAllDevices()),
      builder: (context, snapshot) {
        if (snapshot.connectionState == ConnectionState.none &&
            snapshot.hasData == false) {
          return const Center(child: CircularProgressIndicator());
        }

        if (snapshot.data == null) {
          return const Center(child: CircularProgressIndicator());
        }

        return ListView.builder(
          itemBuilder: (context, index) {
            return Card(
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(24.0),
                ),
                margin: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
                child: Padding(
                  padding: const EdgeInsets.all(12.0),
                  child: GestureDetector(
                    behavior: HitTestBehavior.translucent,
                    onTapUp: (TapUpDetails _) async {
                      var initialData = await _airRepository
                          .getAllDeviceDataPoints(snapshot.data![index].device);
                      if (!mounted) {
                        return;
                      }
                      await Navigator.of(context).push(MaterialPageRoute(
                        builder: (context) {
                          return DeviceInfoBoard(
                            airRepository: _airRepository,
                            device: snapshot.data![index].device,
                            initialData: initialData,
                          );
                        },
                      ));
                    },
                    child: DeviceCardWidget(device: snapshot.data![index]),
                  ),
                ));
          },
          itemCount: snapshot.data?.length,
        );
      },
    );
  }
}

class DeviceCardWidget extends StatelessWidget {
  const DeviceCardWidget({
    super.key,
    required this.device,
  });

  final ConnectedDevice device;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: [
        Padding(
          padding: const EdgeInsets.only(left: 24.0),
          child: Icon(
            Icons.devices,
            color: device.connected
                ? Theme.of(context).colorScheme.primary
                : Theme.of(context).colorScheme.error,
            size: 48,
          ),
        ),
        Expanded(
          child: Column(
            mainAxisAlignment: MainAxisAlignment.end,
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              Text(
                device.device.deviceName,
                style: Theme.of(context).textTheme.titleLarge,
              ),
              const SizedBox(height: 24),
              Text(
                device.device.deviceRoomName,
                style: _getRoomTextStyle(context),
              ),
              const SizedBox(height: 4),
              Text(
                device.connected ? 'Connected' : 'Disconnected',
                style: _getConnectedTextStyle(context),
              ),
              const SizedBox(height: 8),
              _buildMonitoringInfo(context, device.device),
              const SizedBox(height: 8),
            ],
          ),
        ),
      ],
    );
  }

  TextStyle _getConnectedTextStyle(BuildContext context) {
    return TextStyle(
      color: device.connected ? Colors.green.shade400 : Colors.red.shade400,
      fontFamily: Theme.of(context).textTheme.bodyMedium?.fontFamily,
      fontFamilyFallback:
          Theme.of(context).textTheme.bodyMedium?.fontFamilyFallback,
      fontFeatures: Theme.of(context).textTheme.bodyMedium?.fontFeatures,
      fontSize: Theme.of(context).textTheme.bodyMedium?.fontSize,
      fontVariations: Theme.of(context).textTheme.bodyMedium?.fontVariations,
      fontWeight: Theme.of(context).textTheme.bodyMedium?.fontWeight,
      fontStyle: Theme.of(context).textTheme.bodyMedium?.fontStyle,
    );
  }

  TextStyle _getRoomTextStyle(BuildContext context) {
    return TextStyle(
      color: Theme.of(context).textTheme.bodyMedium?.color,
      fontFamily: Theme.of(context).textTheme.bodyMedium?.fontFamily,
      fontFamilyFallback:
          Theme.of(context).textTheme.bodyMedium?.fontFamilyFallback,
      fontFeatures: Theme.of(context).textTheme.bodyMedium?.fontFeatures,
      fontSize: Theme.of(context).textTheme.bodyMedium?.fontSize,
      fontVariations: Theme.of(context).textTheme.bodyMedium?.fontVariations,
      fontWeight: Theme.of(context).textTheme.bodyMedium?.fontWeight,
      fontStyle: FontStyle.italic,
    );
  }
}

Widget _buildMonitoringInfo(BuildContext context, Device device) {
  return Wrap(
    spacing: 1.0,
    runSpacing: 1.0,
    alignment: WrapAlignment.spaceBetween,
    children: _buildMonitoringChips(context, device),
  );
}

List<Widget> _buildMonitoringChips(BuildContext context, Device device) {
  return <Widget>[
    if (device.deviceIsMonitoringPm)
      _buildMonitoringChip(context, 'PM', Colors.blue.shade400)
    else
      _buildMonitoringChip(context, 'PM', Colors.grey),
    const SizedBox(width: 1),
    if (device.deviceIsMonitoringNo2)
      _buildMonitoringChip(context, 'NO2', Colors.red.shade400)
    else
      _buildMonitoringChip(context, 'NO2', Colors.grey),
    const SizedBox(width: 1),
    if (device.deviceIsMonitoringO3)
      _buildMonitoringChip(context, 'O3', Colors.green.shade400)
    else
      _buildMonitoringChip(context, 'O3', Colors.grey),
    const SizedBox(width: 1),
    if (device.deviceIsMonitoringSo2)
      _buildMonitoringChip(context, 'SO2', Colors.orange.shade400)
    else
      _buildMonitoringChip(context, 'SO2', Colors.grey),
    const SizedBox(width: 1),
    if (device.deviceIsMonitoringCo)
      _buildMonitoringChip(context, 'CO', Colors.purple.shade400)
    else
      _buildMonitoringChip(context, 'CO', Colors.grey),
    const SizedBox(width: 1),
  ];
}

Widget _buildMonitoringChip(BuildContext context, String label, Color color) {
  return Container(
    width: 32,
    height: 24,
    decoration: BoxDecoration(
        color: color,
        borderRadius: const BorderRadius.all(
          Radius.circular(14),
        )),
    child: Center(
      child: Text(
        label,
        style: const TextStyle(color: Colors.white, fontSize: 12),
        textAlign: TextAlign.center,
      ),
    ),
  );
}
