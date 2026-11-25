import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:tickly/api.dart';
import 'package:tickly/theme/app_theme.dart';
import 'package:tickly/widgets/priority_label.dart';
import 'package:tickly/widgets/status_chip.dart';

void main() {
  for (final brightness in Brightness.values) {
    testWidgets(
      'chips and labels are readable in light and dark: ${brightness.name}',
      (tester) async {
        tester.platformDispatcher.platformBrightnessTestValue = brightness;
        addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);
        late BuildContext inner;

        await tester.pumpWidget(
          MaterialApp(
            theme: appTheme(Brightness.light),
            darkTheme: appTheme(Brightness.dark),
            themeMode: ThemeMode.system,
            home: Scaffold(
              body: Builder(
                builder: (context) {
                  inner = context;
                  return Column(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      for (final status in statusNames.keys)
                        StatusChip(status: status),
                      for (final priority in priorityNames.keys)
                        PriorityLabel(priority: priority),
                    ],
                  );
                },
              ),
            ),
          ),
        );

        expect(Theme.of(inner).brightness, brightness);
        expect(
          tester.widget<Text>(find.text('Triaged')).style?.color,
          brightness == Brightness.dark
              ? const Color(0xFFA78BFA)
              : const Color(0xFF6D28D9),
        );
        await expectLater(tester, meetsGuideline(textContrastGuideline));
      },
    );
  }
}
