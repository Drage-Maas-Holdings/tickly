import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

/// The last text the app copied, recorded instead of sent to the platform.
String? copiedText;

/// Records the app's clipboard writes, so a scenario can read what was copied.
void watchClipboard(WidgetTester tester) {
  copiedText = null;
  tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
    SystemChannels.platform,
    (call) async {
      if (call.method == 'Clipboard.setData') {
        copiedText =
            (call.arguments as Map<Object?, Object?>)['text'] as String?;
      }
      return null;
    },
  );
}
