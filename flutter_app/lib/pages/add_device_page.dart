import 'package:flutter/material.dart';
import '../services/api_service.dart';

class AddDevicePage extends StatefulWidget {
  final ApiService api;
  final VoidCallback onLogout;

  const AddDevicePage({
    super.key,
    required this.api,
    required this.onLogout,
  });

  @override
  State<AddDevicePage> createState() => _AddDevicePageState();
}

class _AddDevicePageState extends State<AddDevicePage> {
  final _deviceIdCtrl = TextEditingController();
  final _aliasCtrl = TextEditingController();
  bool _binding = false;
  bool _loadingTicket = false;
  String? _ticketToken;
  String? _ticketExpires;

  @override
  void dispose() {
    _deviceIdCtrl.dispose();
    _aliasCtrl.dispose();
    super.dispose();
  }

  Future<void> _bindManual() async {
    final id = _deviceIdCtrl.text.trim();
    if (id.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('请输入设备 ID')),
      );
      return;
    }
    setState(() => _binding = true);
    try {
      await widget.api.bindDevice(id, alias: _aliasCtrl.text.trim());
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('设备 $id 绑定成功')),
      );
      Navigator.pop(context, true);
    } on UnauthorizedException {
      if (mounted) widget.onLogout();
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(e.toString().replaceFirst('Exception: ', ''))),
      );
    } finally {
      if (mounted) setState(() => _binding = false);
    }
  }

  Future<void> _createTicket() async {
    setState(() => _loadingTicket = true);
    try {
      final res = await widget.api.createBindTicket();
      if (!mounted) return;
      setState(() {
        _ticketToken = res['token']?.toString();
        _ticketExpires = res['expires_at']?.toString();
      });
    } on UnauthorizedException {
      if (mounted) widget.onLogout();
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('生成失败: $e')),
      );
    } finally {
      if (mounted) setState(() => _loadingTicket = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: const Color(0xFFF6F1E9),
      appBar: AppBar(
        backgroundColor: const Color(0xFFFBF7F0),
        elevation: 0,
        title: const Text('添加与绑定设备', style: TextStyle(color: Color(0xFF2B241E))),
        iconTheme: const IconThemeData(color: Color(0xFF2B241E)),
      ),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Container(
            padding: const EdgeInsets.all(18),
            decoration: BoxDecoration(
              color: Colors.white,
              borderRadius: BorderRadius.circular(18),
              border: Border.all(color: const Color(0xFFE9DFD0)),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const Text(
                  '方式一：输入 / 扫码设备 ID 绑定',
                  style: TextStyle(
                    fontWeight: FontWeight.bold,
                    fontSize: 15,
                    color: Color(0xFF2B241E),
                  ),
                ),
                const SizedBox(height: 6),
                const Text(
                  '查看 PawNest 3D 机身标签或串口打印的 Device ID（例如 pawnest-a1b2c3）。',
                  style: TextStyle(fontSize: 12, color: Color(0xFF7B6F63)),
                ),
                const SizedBox(height: 14),
                TextField(
                  controller: _deviceIdCtrl,
                  decoration: InputDecoration(
                    labelText: '设备 ID',
                    hintText: '例如 pawnest-a1b2c3 或 esp32-light-001',
                    prefixIcon: const Icon(Icons.qr_code_2),
                    filled: true,
                    fillColor: const Color(0xFFFAF7F2),
                    border: OutlineInputBorder(borderRadius: BorderRadius.circular(12)),
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: _aliasCtrl,
                  decoration: InputDecoration(
                    labelText: '设备别名（可选）',
                    hintText: '例如 客厅猫窝',
                    prefixIcon: const Icon(Icons.pets_rounded),
                    filled: true,
                    fillColor: const Color(0xFFFAF7F2),
                    border: OutlineInputBorder(borderRadius: BorderRadius.circular(12)),
                  ),
                ),
                const SizedBox(height: 14),
                SizedBox(
                  height: 46,
                  child: FilledButton(
                    style: FilledButton.styleFrom(
                      backgroundColor: const Color(0xFF2B241E),
                      foregroundColor: Colors.white,
                      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
                    ),
                    onPressed: _binding ? null : _bindManual,
                    child: Text(_binding ? '绑定中...' : '立即绑定到当前账号'),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          Container(
            padding: const EdgeInsets.all(18),
            decoration: BoxDecoration(
              color: Colors.white,
              borderRadius: BorderRadius.circular(18),
              border: Border.all(color: const Color(0xFFE9DFD0)),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const Text(
                  '方式二：生成配网绑定码（BLE / 热点配网）',
                  style: TextStyle(
                    fontWeight: FontWeight.bold,
                    fontSize: 15,
                    color: Color(0xFF2B241E),
                  ),
                ),
                const SizedBox(height: 6),
                const Text(
                  '申请 5 分钟有效的临时绑定码，配网时随 WiFi 信息发送给 ESP32，设备上线后向 device/{id}/bind 上报即可自动认领。',
                  style: TextStyle(fontSize: 12, color: Color(0xFF7B6F63)),
                ),
                const SizedBox(height: 14),
                if (_ticketToken != null)
                  Container(
                    padding: const EdgeInsets.symmetric(vertical: 16, horizontal: 12),
                    margin: const EdgeInsets.only(bottom: 12),
                    decoration: BoxDecoration(
                      color: const Color(0xFF14181F),
                      borderRadius: BorderRadius.circular(14),
                    ),
                    child: Column(
                      children: [
                        Text(
                          _ticketToken!,
                          style: const TextStyle(
                            color: Color(0xFF7DD3FC),
                            fontSize: 26,
                            fontWeight: FontWeight.bold,
                            letterSpacing: 3,
                          ),
                        ),
                        const SizedBox(height: 6),
                        Text(
                          '有效期至：${_ticketExpires ?? "5 分钟内"}',
                          style: const TextStyle(color: Color(0xFF94A3B8), fontSize: 11),
                        ),
                      ],
                    ),
                  ),
                OutlinedButton.icon(
                  onPressed: _loadingTicket ? null : _createTicket,
                  icon: const Icon(Icons.key_rounded),
                  label: Text(_loadingTicket ? '生成中...' : (_ticketToken == null ? '生成 5 分钟绑定码' : '重新生成绑定码')),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
