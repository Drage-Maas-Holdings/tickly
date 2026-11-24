import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'config.dart';
import 'tickets_page.dart';

void main() {
  runApp(App(api: ApiClient(Uri.parse(apiBaseUrl), token: apiToken)));
}

class App extends StatelessWidget {
  const App({super.key, required this.api});

  final ApiClient api;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'tickly',
      theme: ThemeData(colorSchemeSeed: Colors.teal),
      darkTheme: ThemeData(
        colorSchemeSeed: Colors.teal,
        brightness: Brightness.dark,
      ),
      home: TicketsPage(api: api),
    );
  }
}
