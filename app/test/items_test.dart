// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint, type=warning

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';

import './step/the_api_has_the_items_and.dart';
import './step/the_app_starts.dart';
import './step/i_see_text.dart';
import './step/the_api_has_no_items.dart';
import './step/i_add_the_item.dart';
import './step/the_api_cannot_be_reached.dart';

void main() {
  group('''Items''', () {
    testWidgets('''The list shows the items the API returns''', (tester) async {
      await theApiHasTheItemsAnd(tester, 'milk', 'bread');
      await theAppStarts(tester);
      await iSeeText(tester, 'milk');
      await iSeeText(tester, 'bread');
    });
    testWidgets('''Adding an item shows it in the list''', (tester) async {
      await theApiHasNoItems(tester);
      await theAppStarts(tester);
      await iAddTheItem(tester, 'eggs');
      await iSeeText(tester, 'eggs');
    });
    testWidgets('''An unreachable API shows an error and a retry button''', (
      tester,
    ) async {
      await theApiCannotBeReached(tester);
      await theAppStarts(tester);
      await iSeeText(tester, 'Retry');
    });
  });
}
