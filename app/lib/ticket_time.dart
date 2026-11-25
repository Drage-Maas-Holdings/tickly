const _months = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
];

/// One time as local "24 November 2026, 09:00", in 24-hour form.
String fullTime(DateTime at) {
  final local = at.toLocal();
  final hour = local.hour.toString().padLeft(2, '0');
  final minute = local.minute.toString().padLeft(2, '0');
  return '${local.day} ${_months[local.month - 1]} ${local.year}, $hour:$minute';
}

/// The one rule both clients use for a time that is not shown in full:
/// "just now" under a minute, then minutes, hours and days, with no cut-off.
String relativeTime(DateTime at, DateTime now) {
  final elapsed = now.difference(at);
  if (elapsed < const Duration(minutes: 1)) return 'just now';
  if (elapsed < const Duration(hours: 1)) return '${elapsed.inMinutes} min ago';
  if (elapsed < const Duration(days: 1)) return '${elapsed.inHours} h ago';
  return '${elapsed.inDays} d ago';
}
