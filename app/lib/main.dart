import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'config.dart';
import 'theme/app_theme.dart';
import 'tickets_page.dart';

void main() {
  runApp(App(api: ApiClient(Uri.parse(apiBaseUrl), token: apiToken)));
}

class App extends StatelessWidget {
  const App({super.key, required this.api, this.now});

  final ApiClient api;

  /// The clock the screens read for relative times. Defaults to [DateTime.now].
  final DateTime Function()? now;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'tickly',
      theme: appTheme(Brightness.light),
      darkTheme: appTheme(Brightness.dark),
      themeMode: ThemeMode.system,
      debugShowCheckedModeBanner: false,
      home: TicketsPage(api: api, now: now ?? DateTime.now),
    );
  }
}
