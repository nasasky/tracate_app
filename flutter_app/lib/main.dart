import 'package:flutter/material.dart';
import 'pages/home_page.dart';
import 'pages/login_page.dart';
import 'services/api_service.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  runApp(const PawNestApp());
}

class PawNestApp extends StatefulWidget {
  const PawNestApp({super.key});

  @override
  State<PawNestApp> createState() => _PawNestAppState();
}

class _PawNestAppState extends State<PawNestApp> {
  final ApiService _api = ApiService();

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'PawNest 3D',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(
          seedColor: const Color(0xFF3A3027),
          surface: const Color(0xFFF6F1E9),
        ),
        scaffoldBackgroundColor: const Color(0xFFF6F1E9),
        useMaterial3: true,
      ),
      home: _api.isLoggedIn
          ? HomePage(
              api: _api,
              onLogout: () => setState(() => _api.logout()),
            )
          : LoginPage(
              api: _api,
              onLoginSuccess: () => setState(() {}),
            ),
    );
  }
}
