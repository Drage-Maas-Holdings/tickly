import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has {'Printer jams'} assigned to {'Demo staff'} with a long description
Future<void> theApiHasAssignedToWithALongDescription(
  WidgetTester tester,
  String subject,
  String assignee,
) async {
  fakeApi = FakeTicketsApi();
  fakeApi.addTicket(
    subject,
    'assigned',
    assignee: assignee,
    description:
        'Paper jams on every page, on level 2, since this morning. I have opened the tray and '
        'checked for torn paper, but there is nothing stuck. The printer shows the same jam '
        'message after every restart. I tried the other printer on the same floor and it works, '
        'so the problem is this one. A few of us on the floor need to print today, so it would '
        'help to know whether someone can come and look at it. The display also flashes a '
        'warning about the fuser, which may be related. I have not replaced anything.',
  );
}
