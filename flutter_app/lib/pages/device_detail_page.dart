import 'dart:convert';
import 'package:flutter/material.dart';
import '../models/device.dart';
import '../services/api_service.dart';

class DeviceDetailPage extends StatefulWidget {
  final ApiService api;
  final DeviceItem device;
  final VoidCallback onLogout;

  const DeviceDetailPage({
    super.key,
    required this.api,
    required this.device,
    required this.onLogout,
  });

  @override
  State<DeviceDetailPage> createState() => _DeviceDetailPageState();
}

class _DeviceDetailPageState extends State<DeviceDetailPage> {
  final _cmdController = TextEditingController(text: '{"cmd":"led","state":"on"}');
  List<CommandRecord> _commands = [];
  bool _sending = false;

  @override
  void initState() {
    super.initState();
    _loadCommands();
  }

  @override
  void dispose() {
    _cmdController.dispose();
    super.dispose();
  }

  Future<void> _loadCommands() async {
    try {
      final list = await widget.api.fetchCommands(widget.device.deviceId);
      if (mounted) setState(() => _commands = list);
    } on UnauthorizedException {
      if (mounted) widget.onLogout();
    } catch (_) {}
  }

  Future<void> _send(Map<String, dynamic> payload) async {
    setState(() => _sending = true);
    try {
      await widget.api.sendCommand(widget.device.deviceId, payload);
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('指令已下发')),
      );
      await _loadCommands();
    } on UnauthorizedException {
      if (mounted) widget.onLogout();
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('发送失败: $e')),
      );
    } finally {
      if (mounted) setState(() => _sending = false);
    }
  }

  Future<void> _rename() async {
    final ctrl = TextEditingController(text: widget.device.alias);
    final updated = await showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('修改设备别名'),
        content: TextField(
          controller: ctrl,
          decoration: const InputDecoration(
            hintText: '例如 客厅猫窝',
            border: OutlineInputBorder(),
          ),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx), child: const Text('取消')),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, ctrl.text.trim()),
            child: const Text('保存'),
          ),
        ],
      ),
    );
    if (updated == null || updated.isEmpty) return;
    try {
      await widget.api.updateDeviceAlias(widget.device.deviceId, updated);
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('别名已更新')),
      );
      Navigator.pop(context, true);
    } on UnauthorizedException {
      if (mounted) widget.onLogout();
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('更新失败: $e')),
      );
    }
  }

  Future<void> _unbind() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('解绑设备'),
        content: Text('确定解绑 ${widget.device.displayName} (${widget.device.deviceId}) 吗？解绑后可重新配网绑定到其他账号。'),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('取消')),
          FilledButton(
            style: FilledButton.styleFrom(backgroundColor: const Color(0xFFDC2626)),
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('确认解绑'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      await widget.api.unbindDevice(widget.device.deviceId);
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('设备已解绑')),
      );
      Navigator.pop(context, true);
    } on UnauthorizedException {
      if (mounted) widget.onLogout();
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('解绑失败: $e')),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final d = widget.device;
    return Scaffold(
      backgroundColor: const Color(0xFFF6F1E9),
      appBar: AppBar(
        backgroundColor: const Color(0xFFFBF7F0),
        elevation: 0,
        title: Text(d.displayName, style: const TextStyle(color: Color(0xFF2B241E))),
        iconTheme: const IconThemeData(color: Color(0xFF2B241E)),
        actions: [
          IconButton(
            icon: const Icon(Icons.edit_outlined),
            tooltip: '重命名',
            onPressed: _rename,
          ),
          IconButton(
            icon: const Icon(Icons.link_off),
            tooltip: '解绑设备',
            onPressed: _unbind,
          ),
        ],
      ),
      body: ListView(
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
                    const Text('当前光照度', style: TextStyle(color: Color(0xFF94A3B8), fontSize: 12)),
                    const SizedBox(height: 4),
                    Text(
                      '${d.lightPct ?? '--'}%',
                      style: const TextStyle(
                        color: Colors.white,
                        fontSize: 32,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                  ],
                ),
                Column(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    Text(
                      'AO: ${d.ao ?? '--'}',
                      style: const TextStyle(color: Color(0xFF7DD3FC), fontSize: 14, fontWeight: FontWeight.w600),
                    ),
                    const SizedBox(height: 6),
                    Text(
                      d.isDark == true ? '暗光环境' : d.isDark == false ? '明亮环境' : '状态未知',
                      style: const TextStyle(color: Color(0xFFCBD5E1), fontSize: 12),
                    ),
                  ],
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          Container(
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(
              color: Colors.white,
              borderRadius: BorderRadius.circular(18),
              border: Border.all(color: const Color(0xFFE9DFD0)),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const Text(
                  'IoT 控制指令下发',
                  style: TextStyle(fontWeight: FontWeight.bold, fontSize: 15, color: Color(0xFF2B241E)),
                ),
                const SizedBox(height: 10),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    OutlinedButton(
                      onPressed: _sending ? null : () => _send({'cmd': 'led', 'state': 'on'}),
                      child: const Text('开灯'),
                    ),
                    OutlinedButton(
                      onPressed: _sending ? null : () => _send({'cmd': 'led', 'state': 'off'}),
                      child: const Text('关灯'),
                    ),
                    OutlinedButton(
                      onPressed: _sending ? null : () => _send({'cmd': 'set_interval', 'ms': 2000}),
                      child: const Text('采样 2s'),
                    ),
                    OutlinedButton(
                      onPressed: _sending ? null : () => _send({'cmd': 'status'}),
                      child: const Text('读取状态'),
                    ),
                  ],
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: _cmdController,
                  maxLines: 3,
                  decoration: InputDecoration(
                    filled: true,
                    fillColor: const Color(0xFFFAF7F2),
                    border: OutlineInputBorder(borderRadius: BorderRadius.circular(12)),
                    labelText: '自定义 JSON 指令',
                  ),
                ),
                const SizedBox(height: 12),
                SizedBox(
                  height: 46,
                  child: FilledButton(
                    style: FilledButton.styleFrom(
                      backgroundColor: const Color(0xFF2B241E),
                      foregroundColor: Colors.white,
                      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
                    ),
                    onPressed: _sending
                        ? null
                        : () {
                            try {
                              final parsed = jsonDecode(_cmdController.text) as Map<String, dynamic>;
                              _send(parsed);
                            } catch (_) {
                              ScaffoldMessenger.of(context).showSnackBar(
                                const SnackBar(content: Text('JSON 格式不正确')),
                              );
                            }
                          },
                    child: Text(_sending ? '发送中...' : '下发指令'),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          const Text(
            '最近指令与 ACK 回执',
            style: TextStyle(fontWeight: FontWeight.bold, fontSize: 15, color: Color(0xFF2B241E)),
          ),
          const SizedBox(height: 8),
          if (_commands.isEmpty)
            const Padding(
              padding: EdgeInsets.all(20),
              child: Center(child: Text('暂无指令记录', style: TextStyle(color: Color(0xFF8C7E70)))),
            )
          else
            ..._commands.map((c) {
              final Color bg;
              final Color fg;
              if (c.status == 'acked') {
                bg = const Color(0xFFECFDF3);
                fg = const Color(0xFF16A34A);
              } else if (c.status == 'sent') {
                bg = const Color(0xFFFFFBEB);
                fg = const Color(0xFFD97706);
              } else {
                bg = const Color(0xFFFEF2F2);
                fg = const Color(0xFFDC2626);
              }
              final ackText = c.errorMsg.isNotEmpty
                  ? '错误: ${c.errorMsg}'
                  : c.ackPayload != null
                      ? '回执: ${c.ackPayload!['msg'] ?? jsonEncode(c.ackPayload)}'
                      : '';
              return Container(
                margin: const EdgeInsets.only(bottom: 8),
                decoration: BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.circular(14),
                  border: Border.all(color: const Color(0xFFE9DFD0)),
                ),
                child: ListTile(
                  dense: true,
                  title: Text(jsonEncode(c.payload), style: const TextStyle(fontSize: 13)),
                  subtitle: Text(ackText.isNotEmpty ? '${c.topic}\n$ackText' : c.topic),
                  isThreeLine: ackText.isNotEmpty,
                  trailing: Container(
                    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
                    decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
                    child: Text(c.status, style: TextStyle(color: fg, fontSize: 11, fontWeight: FontWeight.w600)),
                  ),
                ),
              );
            }),
        ],
      ),
    );
  }
}
