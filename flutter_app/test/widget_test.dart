import 'package:flutter_test/flutter_test.dart';
import 'package:esp32mq_app/main.dart';

void main() {
  testWidgets('PawNestApp renders login screen', (WidgetTester tester) async {
    await tester.pumpWidget(const PawNestApp());
    expect(find.text('PawNest 3D'), findsOneWidget);
    expect(find.text('进入控制台'), findsOneWidget);
  });
}
