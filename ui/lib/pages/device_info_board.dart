import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:syncfusion_flutter_charts/charts.dart';
import 'package:ui/models/air.dart';
import 'package:ui/models/device.dart';
import 'package:ui/repositories/air_data_repository.dart';
import 'package:intl/intl.dart';

enum ParticleType { pm, no2, o3, so2, co }

class DeviceInfoBoard extends StatelessWidget {
  const DeviceInfoBoard({
    super.key,
    required this.device,
    required this.airRepository,
    required this.initialData,
  });
  final Device device;
  final AirRepository airRepository;
  final List<Air> initialData;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Dashboard'),
      ),
      body: StreamBuilder(
        initialData: initialData,
        stream: Stream.periodic(const Duration(seconds: 4))
            .asyncMap((event) => airRepository.getAllDeviceDataPoints(device)),
        builder: (context, snapshot) {
          if (snapshot.connectionState == ConnectionState.none &&
              snapshot.hasData == false) {
            return const Center(child: CircularProgressIndicator());
          }

          if (snapshot.data == null) {
            return const Center(child: CircularProgressIndicator());
          }

          return ListView(
            children: [
              _buildGraph(
                  'Particulate Matter', snapshot.data!, ParticleType.pm),
              _buildGraph('Nitrogen Dioxide', snapshot.data!, ParticleType.no2),
              _buildGraph('Ozone', snapshot.data!, ParticleType.o3),
              _buildGraph('Sulfur Dioxide', snapshot.data!, ParticleType.so2),
              _buildGraph('Carbon Monoxide', snapshot.data!, ParticleType.co),
            ],
          );
        },
      ),
    );
  }

  Widget _buildGraph(String title, List<Air> points, ParticleType v) {
    return Card(
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(24.0),
      ),
      margin: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
      child: Container(
        margin: const EdgeInsets.symmetric(
          horizontal: 8,
        ),
        child: SfCartesianChart(
            primaryXAxis: DateTimeAxis(dateFormat: DateFormat.Hms()),
            title: ChartTitle(
                text: title,
                textStyle:
                    const TextStyle(fontSize: 18, fontWeight: FontWeight.bold)),
            series: <ChartSeries>[
              LineSeries<Air, DateTime>(
                  animationDuration: 1000,
                  dataSource: points,
                  xValueMapper: (data, index) => data.timestamp,
                  yValueMapper: (var data, index) {
                    if (v == ParticleType.pm) {
                      return data.particulateMatter;
                    } else if (v == ParticleType.no2) {
                      return data.nitrogenDioxide;
                    } else if (v == ParticleType.o3) {
                      return data.ozone;
                    } else if (v == ParticleType.so2) {
                      return data.sulfurDioxide;
                    } else if (v == ParticleType.co) {
                      return data.carbonMonoxide;
                    }
                    if (kDebugMode) {
                      print('THIS SHOULD NOT HAPPEN');
                    }
                    return 0;
                  }),
            ]),
      ),
    );
  }
}
