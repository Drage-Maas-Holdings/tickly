// The app with Flutter Driver's extension on, for an agent to drive on the phone (make run-agent).
// Never import flutter_driver from lib/, or it ships in the release build.
import 'package:flutter_driver/driver_extension.dart';
import 'package:tickly/main.dart' as app;

void main() {
  enableFlutterDriverExtension();
  app.main();
}
