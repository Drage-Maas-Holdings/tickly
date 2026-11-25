import 'package:material_ui/material_ui.dart';

/// The status and priority colours the app's widgets read from the theme.
///
/// They are the same hues the staff screen uses, and the light theme takes the
/// 700 shade of each hue so the text keeps its contrast.
@immutable
class TicklyColors extends ThemeExtension<TicklyColors> {
  const TicklyColors({
    required this.brightness,
    required this.statusColors,
    required this.priorityColors,
  });

  /// The colours for one brightness.
  factory TicklyColors.of(Brightness brightness) {
    final dark = brightness == Brightness.dark;
    return TicklyColors(
      brightness: brightness,
      statusColors: dark ? _statusDark : _statusLight,
      priorityColors: dark ? _priorityDark : _priorityLight,
    );
  }

  static const _statusDark = <String, Color>{
    'submitted': Color(0xFFA1A1AA),
    'triaged': Color(0xFFA78BFA),
    'assigned': Color(0xFF60A5FA),
    'in_progress': Color(0xFFFBBF24),
    'resolved': Color(0xFF34D399),
    'closed': Color(0xFF8E8E96),
  };

  static const _statusLight = <String, Color>{
    'submitted': Color(0xFF52525B),
    'triaged': Color(0xFF6D28D9),
    'assigned': Color(0xFF1D4ED8),
    'in_progress': Color(0xFF92400E),
    'resolved': Color(0xFF065F46),
    'closed': Color(0xFF3F3F46),
  };

  static const _priorityDark = <String, Color>{
    'low': Color(0xFFA1A1AA),
    'medium': Color(0xFFFBBF24),
    'high': Color(0xFFF87171),
  };

  static const _priorityLight = <String, Color>{
    'low': Color(0xFFA1A1AA),
    'medium': Color(0xFFFBBF24),
    'high': Color(0xFFB91C1C),
  };

  /// The brightness the colours were picked for.
  final Brightness brightness;

  /// The status text and dot colour, keyed by the API's status.
  final Map<String, Color> statusColors;

  /// The priority bar colour, keyed by the API's priority.
  final Map<String, Color> priorityColors;

  /// The alpha of a status colour behind its label.
  double get backgroundAlpha => brightness == Brightness.dark ? 0.15 : 0.12;

  /// One status's text and dot colour.
  Color status(String key) => statusColors[key] ?? statusColors['submitted']!;

  /// One status's tinted background.
  Color statusBackground(String key) =>
      status(key).withValues(alpha: backgroundAlpha);

  /// One priority's bar colour.
  Color priority(String key) => priorityColors[key] ?? priorityColors['low']!;

  @override
  TicklyColors copyWith({
    Brightness? brightness,
    Map<String, Color>? statusColors,
    Map<String, Color>? priorityColors,
  }) => TicklyColors(
    brightness: brightness ?? this.brightness,
    statusColors: statusColors ?? this.statusColors,
    priorityColors: priorityColors ?? this.priorityColors,
  );

  @override
  TicklyColors lerp(ThemeExtension<TicklyColors>? other, double t) {
    if (other is! TicklyColors) return this;
    return TicklyColors(
      brightness: t < 0.5 ? brightness : other.brightness,
      statusColors: {
        for (final key in statusColors.keys)
          key: Color.lerp(statusColors[key], other.statusColors[key], t)!,
      },
      priorityColors: {
        for (final key in priorityColors.keys)
          key: Color.lerp(priorityColors[key], other.priorityColors[key], t)!,
      },
    );
  }
}

/// The app's theme for one brightness, built from the shared seed.
ThemeData appTheme(Brightness brightness) {
  final scheme = ColorScheme.fromSeed(
    seedColor: const Color(0xFF614FEA),
    // Fidelity keeps the logo's saturated purple; the default tonal spot fades it.
    dynamicSchemeVariant: DynamicSchemeVariant.fidelity,
    brightness: brightness,
  );
  final radius = BorderRadius.circular(12);
  final buttonShape = RoundedRectangleBorder(borderRadius: radius);

  return ThemeData(
    colorScheme: scheme,
    extensions: [TicklyColors.of(brightness)],
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      border: OutlineInputBorder(borderRadius: radius),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        minimumSize: const Size(0, 52),
        shape: buttonShape,
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        minimumSize: const Size(0, 52),
        shape: buttonShape,
      ),
    ),
  );
}
