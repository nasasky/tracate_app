import 'dart:convert';
import 'package:http/http.dart' as http;
import '../models/device.dart';

class UnauthorizedException implements Exception {
  final String message;
  UnauthorizedException([this.message = '登录已过期，请重新登录']);
  @override
  String toString() => message;
}

class ApiService {
  String baseUrl;
  String token;
  UserInfo? currentUser;

  /// Android 模拟器访问宿主机默认使用 http://10.0.2.2:8080
  /// 真机调试请改为电脑局域网 IP，例如 http://192.168.1.100:8080
  ApiService({
    this.baseUrl = 'http://10.0.2.2:8080',
    this.token = '',
  });

  bool get isLoggedIn => token.isNotEmpty;

  Map<String, String> get _headers => {
        'Content-Type': 'application/json',
        if (token.isNotEmpty) 'Authorization': 'Bearer $token',
      };

  Future<UserInfo> login(String username, String password) async {
    final uri = Uri.parse('$baseUrl/api/v1/auth/login');
    final resp = await http
        .post(
          uri,
          headers: const {'Content-Type': 'application/json'},
          body: jsonEncode({'username': username, 'password': password}),
        )
        .timeout(const Duration(seconds: 8));
    final data = jsonDecode(resp.body) as Map<String, dynamic>;
    if (resp.statusCode != 200) {
      throw Exception(data['error']?.toString() ?? 'HTTP ${resp.statusCode}');
    }
    token = data['token']?.toString() ?? '';
    currentUser = UserInfo.fromJson(data['user'] as Map<String, dynamic>);
    return currentUser!;
  }

  void logout() {
    token = '';
    currentUser = null;
  }

  Future<List<DeviceItem>> fetchDevices() async {
    final uri = Uri.parse('$baseUrl/api/v1/devices');
    final resp =
        await http.get(uri, headers: _headers).timeout(const Duration(seconds: 6));
    if (resp.statusCode == 401) throw UnauthorizedException();
    if (resp.statusCode != 200) {
      throw Exception('HTTP ${resp.statusCode}: ${resp.body}');
    }
    final data = jsonDecode(resp.body) as Map<String, dynamic>;
    final items = (data['items'] as List<dynamic>? ?? []);
    return items
        .map((e) => DeviceItem.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<List<CommandRecord>> fetchCommands(String deviceId) async {
    final uri = Uri.parse('$baseUrl/api/v1/devices/$deviceId/commands?limit=25');
    final resp =
        await http.get(uri, headers: _headers).timeout(const Duration(seconds: 6));
    if (resp.statusCode == 401) throw UnauthorizedException();
    if (resp.statusCode != 200) {
      throw Exception('HTTP ${resp.statusCode}: ${resp.body}');
    }
    final data = jsonDecode(resp.body) as Map<String, dynamic>;
    final items = (data['items'] as List<dynamic>? ?? []);
    return items
        .map((e) => CommandRecord.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  Future<CommandRecord> sendCommand(
    String deviceId,
    Map<String, dynamic> payload,
  ) async {
    final uri = Uri.parse('$baseUrl/api/v1/devices/$deviceId/commands');
    final resp = await http
        .post(
          uri,
          headers: _headers,
          body: jsonEncode({'payload': payload}),
        )
        .timeout(const Duration(seconds: 6));
    if (resp.statusCode == 401) throw UnauthorizedException();
    if (resp.statusCode != 200) {
      throw Exception('HTTP ${resp.statusCode}: ${resp.body}');
    }
    final data = jsonDecode(resp.body) as Map<String, dynamic>;
    return CommandRecord.fromJson(data);
  }

  Future<Map<String, dynamic>> createBindTicket() async {
    final uri = Uri.parse('$baseUrl/api/v1/devices/bind-ticket');
    final resp =
        await http.post(uri, headers: _headers).timeout(const Duration(seconds: 6));
    if (resp.statusCode == 401) throw UnauthorizedException();
    final data = jsonDecode(resp.body) as Map<String, dynamic>;
    if (resp.statusCode != 200) {
      throw Exception(data['error']?.toString() ?? 'HTTP ${resp.statusCode}');
    }
    return data;
  }

  Future<void> bindDevice(String deviceId, {String alias = ''}) async {
    final uri = Uri.parse('$baseUrl/api/v1/devices/bind');
    final resp = await http
        .post(
          uri,
          headers: _headers,
          body: jsonEncode({'device_id': deviceId, 'alias': alias}),
        )
        .timeout(const Duration(seconds: 6));
    if (resp.statusCode == 401) throw UnauthorizedException();
    final data = jsonDecode(resp.body) as Map<String, dynamic>;
    if (resp.statusCode != 200) {
      throw Exception(data['error']?.toString() ?? 'HTTP ${resp.statusCode}');
    }
  }

  Future<void> updateDeviceAlias(String deviceId, String alias) async {
    final uri = Uri.parse('$baseUrl/api/v1/devices/$deviceId/alias');
    final resp = await http
        .put(
          uri,
          headers: _headers,
          body: jsonEncode({'alias': alias}),
        )
        .timeout(const Duration(seconds: 6));
    if (resp.statusCode == 401) throw UnauthorizedException();
    if (resp.statusCode != 200) {
      final data = jsonDecode(resp.body) as Map<String, dynamic>;
      throw Exception(data['error']?.toString() ?? 'HTTP ${resp.statusCode}');
    }
  }

  Future<void> unbindDevice(String deviceId) async {
    final uri = Uri.parse('$baseUrl/api/v1/devices/$deviceId/bind');
    final resp =
        await http.delete(uri, headers: _headers).timeout(const Duration(seconds: 6));
    if (resp.statusCode == 401) throw UnauthorizedException();
    if (resp.statusCode != 200) {
      final data = jsonDecode(resp.body) as Map<String, dynamic>;
      throw Exception(data['error']?.toString() ?? 'HTTP ${resp.statusCode}');
    }
  }
}
