import 'dart:async';
import 'package:flutter/material.dart';
import '../models/device.dart';
import '../services/api_service.dart';
import 'add_device_page.dart';
import 'device_detail_page.dart';

class HomePage extends StatefulWidget {
  final ApiService api;
  final VoidCallback onLogout;

  const HomePage({
    super.key,
    required this.api,
    required this.onLogout,
  });

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  List<DeviceItem> _devices = [];
  String? _error;
  bool _loading = false;
  Timer? _timer;

  @override
  void initState() {
    super.initState();
    _refresh();
    _timer = Timer.periodic(const Duration(seconds: 3), (_) => _refresh(silent: true));
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  Future<void> _refresh({bool silent = false}) async {
    if (!silent) setState(() => _loading = true);
    try {
      final list = await widget.api.fetchDevices();
      if (!mounted) return;
      setState(() {
        _devices = list;
        _error = null;
      });
    } on UnauthorizedException {
      if (!mounted) return;
      widget.onLogout();
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = e.toString());
    } finally {
      if (mounted && !silent) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final user = widget.api.currentUser;
    final onlineCount = _devices.where((d) => d.online).length;

    return Scaffold(
      backgroundColor: const Color(0xFFF6F1E9),
      appBar: AppBar(
        backgroundColor: const Color(0xFFFBF7F0),
        elevation: 0,
        title: const Row(
          children: [
            Icon(Icons.pets_rounded, color: Color(0xFFF06C82), size: 22),
            SizedBox(width: 8),
            Text(
              'PawNest 3D',
              style: TextStyle(
                color: Color(0xFF2B241E),
                fontWeight: FontWeight.bold,
                fontSize: 18,
              ),
            ),
          ],
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.add_circle_outline, color: Color(0xFF5C5148)),
            tooltip: '添加设备',
            onPressed: () async {
              final added = await Navigator.push<bool>(
                context,
                MaterialPageRoute(
                  builder: (_) => AddDevicePage(
                    api: widget.api,
                    onLogout: widget.onLogout,
                  ),
                ),
              );
              if (added == true) _refresh();
            },
          ),
          IconButton(
            icon: const Icon(Icons.refresh, color: Color(0xFF5C5148)),
            onPressed: _refresh,
          ),
          IconButton(
            icon: const Icon(Icons.logout, color: Color(0xFF5C5148)),
            tooltip: '退出登录',
            onPressed: widget.onLogout,
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _refresh,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Container(
              padding: const EdgeInsets.all(18),
              decoration: BoxDecoration(
                color: const Color(0xFF14181F),
                borderRadius: BorderRadius.circular(18),
              ),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        '你好，${user?.displayName.isNotEmpty == true ? user!.displayName : (user?.username ?? "管理员")}',
                        style: const TextStyle(color: Color(0xFF94A3B8), fontSize: 12),
                      ),
                      const SizedBox(height: 4),
                      Text(
                        '在线设备 $onlineCount / ${_devices.length}',
                        style: const TextStyle(
                          color: Colors.white,
                          fontSize: 20,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                    ],
                  ),
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
                    decoration: BoxDecoration(
                      color: const Color(0xFF1E293B),
                      borderRadius: BorderRadius.circular(999),
                    ),
                    child: const Row(
                      children: [
                        Icon(Icons.circle, color: Color(0xFF4ADE80), size: 8),
                        SizedBox(width: 6),
                        Text(
                          'MQTT',
                          style: TextStyle(
                            color: Color(0xFF7DD3FC),
                            fontSize: 12,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 16),
            if (_error != null)
              Container(
                margin: const EdgeInsets.only(bottom: 12),
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: const Color(0xFFFEF2F2),
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(color: const Color(0xFFFECACA)),
                ),
                child: Text('连接后端失败：$_error', style: const TextStyle(color: Color(0xFFDC2626), fontSize: 12)),
              ),
            if (_loading && _devices.isEmpty)
              const Padding(
                padding: EdgeInsets.all(36),
                child: Center(child: CircularProgressIndicator()),
              )
            else if (_devices.isEmpty)
              const Padding(
                padding: EdgeInsets.all(36),
                child: Center(
                  child: Text('暂无设备上报，等待 ESP32 MQTT 同步...', style: TextStyle(color: Color(0xFF7B6F63))),
                ),
              )
            else
              ..._devices.map(
                (d) => Container(
                  margin: const EdgeInsets.only(bottom: 12),
                  decoration: BoxDecoration(
                    color: Colors.white,
                    borderRadius: BorderRadius.circular(18),
                    border: Border.all(color: const Color(0xFFE9DFD0)),
                  ),
                  child: ListTile(
                    contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
                    title: Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        Expanded(
                          child: Text(
                            d.displayName,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(
                              fontWeight: FontWeight.bold,
                              color: Color(0xFF2B241E),
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                        Container(
                          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
                          decoration: BoxDecoration(
                            color: d.online ? const Color(0xFFECFDF3) : const Color(0xFFF3F4F6),
                            borderRadius: BorderRadius.circular(999),
                          ),
                          child: Text(
                            d.online ? '在线' : '离线',
                            style: TextStyle(
                              fontSize: 11,
                              fontWeight: FontWeight.w600,
                              color: d.online ? const Color(0xFF16A34A) : const Color(0xFF6B7280),
                            ),
                          ),
                        ),
                      ],
                    ),
                    subtitle: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const SizedBox(height: 10),
                        ClipRRect(
                          borderRadius: BorderRadius.circular(999),
                          child: LinearProgressIndicator(
                            minHeight: 8,
                            backgroundColor: const Color(0xFFF5ECE0),
                            color: const Color(0xFFD9944A),
                            value: ((d.lightPct ?? 0).clamp(0, 100)) / 100.0,
                          ),
                        ),
                        const SizedBox(height: 8),
                        Text(
                          '光照: ${d.lightPct ?? '--'}%   ·   AO: ${d.ao ?? '--'}   ·   环境: ${d.isDark == true ? "暗光" : d.isDark == false ? "明亮" : "--"}',
                          style: const TextStyle(fontSize: 12, color: Color(0xFF6E6154)),
                        ),
                      ],
                    ),
                    onTap: () async {
                      final changed = await Navigator.push<bool>(
                        context,
                        MaterialPageRoute(
                          builder: (_) => DeviceDetailPage(
                            api: widget.api,
                            device: d,
                            onLogout: widget.onLogout,
                          ),
                        ),
                      );
                      if (changed == true) _refresh();
                    },
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
