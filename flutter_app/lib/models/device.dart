class UserInfo {
  final int id;
  final String username;
  final String displayName;
  final List<String> roleCodes;

  UserInfo({
    required this.id,
    required this.username,
    required this.displayName,
    required this.roleCodes,
  });

  factory UserInfo.fromJson(Map<String, dynamic> json) {
    final roles = (json['role_codes'] as List<dynamic>? ?? [])
        .map((e) => e.toString())
        .toList();
    return UserInfo(
      id: (json['id'] as num?)?.toInt() ?? 0,
      username: json['username']?.toString() ?? '',
      displayName: json['display_name']?.toString() ?? '',
      roleCodes: roles,
    );
  }
}

class DeviceItem {
  final String deviceId;
  final String name;
  final String alias;
  final bool isOwner;
  final bool online;
  final DateTime? lastSeenAt;
  final Map<String, dynamic> lastPayload;

  DeviceItem({
    required this.deviceId,
    required this.name,
    this.alias = '',
    this.isOwner = false,
    required this.online,
    required this.lastSeenAt,
    required this.lastPayload,
  });

  String get displayName => alias.isNotEmpty ? alias : (name.isNotEmpty ? name : deviceId);
  int? get lightPct => (lastPayload['light_pct'] as num?)?.toInt();
  int? get ao => (lastPayload['ao'] as num?)?.toInt();
  bool? get isDark => lastPayload['is_dark'] as bool?;
  bool? get ledOn => lastPayload['led_on'] as bool?;
  int? get intervalMs => (lastPayload['interval_ms'] as num?)?.toInt();

  factory DeviceItem.fromJson(Map<String, dynamic> json) {
    final rawPayload = json['last_payload'];
    return DeviceItem(
      deviceId: json['device_id']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      alias: json['alias']?.toString() ?? '',
      isOwner: json['is_owner'] == true,
      online: json['online'] == true,
      lastSeenAt: json['last_seen_at'] != null
          ? DateTime.tryParse(json['last_seen_at'].toString())
          : null,
      lastPayload: rawPayload is Map<String, dynamic> ? rawPayload : {},
    );
  }
}

class CommandRecord {
  final int id;
  final String topic;
  final Map<String, dynamic> payload;
  final String status;
  final String errorMsg;
  final Map<String, dynamic>? ackPayload;
  final DateTime? ackedAt;
  final DateTime? createdAt;

  CommandRecord({
    required this.id,
    required this.topic,
    required this.payload,
    required this.status,
    required this.errorMsg,
    this.ackPayload,
    this.ackedAt,
    required this.createdAt,
  });

  factory CommandRecord.fromJson(Map<String, dynamic> json) {
    final rawPayload = json['payload'];
    final rawAck = json['ack_payload'];
    return CommandRecord(
      id: (json['id'] as num?)?.toInt() ?? 0,
      topic: json['topic']?.toString() ?? '',
      payload: rawPayload is Map<String, dynamic> ? rawPayload : {},
      status: json['status']?.toString() ?? '',
      errorMsg: json['error_msg']?.toString() ?? '',
      ackPayload: rawAck is Map<String, dynamic> ? rawAck : null,
      ackedAt: json['acked_at'] != null
          ? DateTime.tryParse(json['acked_at'].toString())
          : null,
      createdAt: json['created_at'] != null
          ? DateTime.tryParse(json['created_at'].toString())
          : null,
    );
  }
}
