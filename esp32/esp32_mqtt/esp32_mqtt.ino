#include <WiFi.h>
#include <PubSubClient.h>

// 改成你的 WiFi
const char* WIFI_SSID = "NASASKY";
const char* WIFI_PASSWORD = "NaSa98035216SKY";

// 改成你的 MQTT 服务器
const char* MQTT_HOST = "106.53.203.219";
const uint16_t MQTT_PORT = 1883;

// 如果服务器需要账号密码就填，没有就留空
const char* MQTT_USER = "";
const char* MQTT_PASSWORD = "";

// 可选：手动指定设备 ID（留空则自动基于 ESP32 芯片 MAC 生成唯一 ID，支持多设备直接烧录同一份固件）
const char* DEVICE_ID_OVERRIDE = "";

String deviceId;
String mqttClientId;
String mqttTopicCmd;
String mqttTopicState;
String mqttTopicAck;

// 板载 LED（常见 ESP32 DevKit 为 GPIO 2，如不同请按开发板修改）
const int LED_PIN = 2;

// 光敏电阻传感器引脚定义
// 注意：开启 WiFi 时，ESP32 只能使用 ADC1 引脚进行 analogRead()
// ADC1 引脚在开发板左侧：32、33、34、35、36(VP)、39(VN)
const int LIGHT_AO_PIN = 34;  // 接模块 AO（模拟量输出，ADC1）
const int LIGHT_DO_PIN = -1;  // DO 未接，设为 -1

// 上报间隔（毫秒），可通过 MQTT 指令动态调整
unsigned long publishIntervalMs = 2000;
const unsigned long RECONNECT_INTERVAL_MS = 3000;

// 常见 LM393 光敏模块为“越亮数值越低，越暗数值越高”
// 如果你的模块相反，请改为 false
const bool INVERT_BRIGHTNESS = true;

WiFiClient espClient;
PubSubClient client(espClient);

unsigned long lastPublishMs = 0;
unsigned long lastReconnectMs = 0;
bool ledState = false;

int readLightAOAveraged(int pin, int samples = 8) {
  long sum = 0;
  for (int i = 0; i < samples; i++) {
    sum += analogRead(pin);
    delay(2);
  }
  return (int)(sum / samples);
}

void publishLightState() {
  int aoRaw = readLightAOAveraged(LIGHT_AO_PIN);
  int lightPct = INVERT_BRIGHTNESS
                     ? (int)((4095 - aoRaw) * 100L / 4095)
                     : (int)(aoRaw * 100L / 4095);
  lightPct = constrain(lightPct, 0, 100);

  int doVal = -1;
  bool isDark = (aoRaw > 2048);
  char payload[192];
  if (LIGHT_DO_PIN >= 0) {
    doVal = digitalRead(LIGHT_DO_PIN);
    // LM393 模块通常光线暗（高于阈值）时 DO 输出 HIGH
    isDark = (doVal == HIGH);
    snprintf(payload, sizeof(payload),
             "{\"ao\":%d,\"light_pct\":%d,\"do\":%d,\"is_dark\":%s,\"led_on\":%s,\"interval_ms\":%lu}",
             aoRaw, lightPct, doVal, isDark ? "true" : "false", ledState ? "true" : "false", publishIntervalMs);
  } else {
    snprintf(payload, sizeof(payload),
             "{\"ao\":%d,\"light_pct\":%d,\"is_dark\":%s,\"led_on\":%s,\"interval_ms\":%lu}",
             aoRaw, lightPct, isDark ? "true" : "false", ledState ? "true" : "false", publishIntervalMs);
  }

  Serial.print("Light -> ");
  Serial.println(payload);

  if (client.connected()) {
    bool ok = client.publish(mqttTopicState.c_str(), payload);
    if (!ok) {
      Serial.println("MQTT publish failed");
    }
  }
}

void publishAck(long cmdId, const char* cmd, bool ok, const char* msg) {
  if (!client.connected()) {
    return;
  }
  char ack[256];
  if (cmdId > 0) {
    snprintf(ack, sizeof(ack),
             "{\"cmd_id\":%ld,\"cmd\":\"%s\",\"ok\":%s,\"msg\":\"%s\",\"led_on\":%s,\"interval_ms\":%lu}",
             cmdId, cmd, ok ? "true" : "false", msg, ledState ? "true" : "false", publishIntervalMs);
  } else {
    snprintf(ack, sizeof(ack),
             "{\"cmd\":\"%s\",\"ok\":%s,\"msg\":\"%s\",\"led_on\":%s,\"interval_ms\":%lu}",
             cmd, ok ? "true" : "false", msg, ledState ? "true" : "false", publishIntervalMs);
  }
  Serial.print("ACK -> ");
  Serial.println(ack);
  client.publish(mqttTopicAck.c_str(), ack);
}

// 轻量 JSON 字段提取（无额外库依赖，适用于简单扁平 JSON）
bool extractJsonString(const String& json, const char* key, String& out) {
  String pattern = String("\"") + key + "\"";
  int idx = json.indexOf(pattern);
  if (idx < 0) return false;
  int colon = json.indexOf(':', idx + pattern.length());
  if (colon < 0) return false;
  int startQuote = json.indexOf('"', colon + 1);
  if (startQuote < 0) return false;
  int endQuote = json.indexOf('"', startQuote + 1);
  if (endQuote < 0) return false;
  out = json.substring(startQuote + 1, endQuote);
  return true;
}

bool extractJsonLong(const String& json, const char* key, long& out) {
  String pattern = String("\"") + key + "\"";
  int idx = json.indexOf(pattern);
  if (idx < 0) return false;
  int colon = json.indexOf(':', idx + pattern.length());
  if (colon < 0) return false;
  int pos = colon + 1;
  while (pos < (int)json.length() && (json[pos] == ' ' || json[pos] == '\t' || json[pos] == '\r' || json[pos] == '\n')) {
    pos++;
  }
  int end = pos;
  if (end < (int)json.length() && json[end] == '-') end++;
  while (end < (int)json.length() && isDigit(json[end])) end++;
  if (end == pos || (end == pos + 1 && json[pos] == '-')) return false;
  out = json.substring(pos, end).toInt();
  return true;
}

void setup() {
  Serial.begin(115200);
  delay(1000);

  pinMode(LED_PIN, OUTPUT);
  digitalWrite(LED_PIN, LOW);

  // 配置 ADC 分辨率为 12 位 (0~4095)，量程 0~3.3V
  analogReadResolution(12);
  analogSetPinAttenuation(LIGHT_AO_PIN, ADC_11db);

  if (LIGHT_DO_PIN >= 0) {
    pinMode(LIGHT_DO_PIN, INPUT);
  }

  Serial.println("Connecting WiFi...");
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);

  while (WiFi.status() != WL_CONNECTED) {
    delay(500);
    Serial.print(".");
  }

  // 生成多设备唯一 ID（例如 pawnest-a1b2c3）
  if (DEVICE_ID_OVERRIDE[0] != '\0') {
    deviceId = String(DEVICE_ID_OVERRIDE);
  } else {
    uint64_t chipId = ESP.getEfuseMac();
    char idBuf[32];
    snprintf(idBuf, sizeof(idBuf), "pawnest-%06llx", (unsigned long long)(chipId & 0xFFFFFFULL));
    deviceId = String(idBuf);
  }
  mqttClientId = deviceId;
  mqttTopicState = "device/" + deviceId + "/state";
  mqttTopicCmd = "device/" + deviceId + "/cmd";
  mqttTopicAck = "device/" + deviceId + "/ack";

  Serial.println();
  Serial.print("WiFi connected, IP: ");
  Serial.println(WiFi.localIP());
  Serial.print("Device ID: ");
  Serial.println(deviceId);
  Serial.print("State Topic: ");
  Serial.println(mqttTopicState);
  Serial.print("Cmd Topic: ");
  Serial.println(mqttTopicCmd);

  client.setServer(MQTT_HOST, MQTT_PORT);
  client.setBufferSize(512);
  client.setCallback(mqttCallback);
}

void mqttCallback(char* topic, byte* payload, unsigned int length) {
  String msg;
  msg.reserve(length + 1);
  for (unsigned int i = 0; i < length; i++) {
    msg += (char)payload[i];
  }

  Serial.print("Received topic: ");
  Serial.println(topic);
  Serial.print("Payload: ");
  Serial.println(msg);

  long cmdId = -1;
  extractJsonLong(msg, "cmd_id", cmdId);

  String cmd;
  if (!extractJsonString(msg, "cmd", cmd)) {
    publishAck(cmdId, "unknown", false, "missing cmd field");
    return;
  }

  if (cmd == "led") {
    String state;
    if (!extractJsonString(msg, "state", state)) {
      publishAck(cmdId, "led", false, "missing state field");
      return;
    }
    if (state == "on") {
      ledState = true;
      digitalWrite(LED_PIN, HIGH);
      publishAck(cmdId, "led", true, "led on");
      publishLightState();
    } else if (state == "off") {
      ledState = false;
      digitalWrite(LED_PIN, LOW);
      publishAck(cmdId, "led", true, "led off");
      publishLightState();
    } else if (state == "toggle") {
      ledState = !ledState;
      digitalWrite(LED_PIN, ledState ? HIGH : LOW);
      publishAck(cmdId, "led", true, ledState ? "led on" : "led off");
      publishLightState();
    } else {
      publishAck(cmdId, "led", false, "invalid state");
    }
  } else if (cmd == "set_interval") {
    long ms = 0;
    if (!extractJsonLong(msg, "ms", ms) || ms < 500 || ms > 60000) {
      publishAck(cmdId, "set_interval", false, "ms must be 500..60000");
      return;
    }
    publishIntervalMs = (unsigned long)ms;
    publishAck(cmdId, "set_interval", true, "interval updated");
    publishLightState();
  } else if (cmd == "status") {
    publishLightState();
    publishAck(cmdId, "status", true, "state reported");
  } else {
    publishAck(cmdId, cmd.c_str(), false, "unsupported cmd");
  }
}

void reconnect() {
  unsigned long now = millis();
  if (now - lastReconnectMs < RECONNECT_INTERVAL_MS) {
    return;
  }
  lastReconnectMs = now;

  Serial.println("Connecting MQTT...");

  bool ok;
  if (MQTT_USER[0] != '\0') {
    ok = client.connect(mqttClientId.c_str(), MQTT_USER, MQTT_PASSWORD);
  } else {
    ok = client.connect(mqttClientId.c_str());
  }

  if (ok) {
    Serial.println("MQTT connected");
    client.subscribe(mqttTopicCmd.c_str());
  } else {
    Serial.print("MQTT connect failed, state: ");
    Serial.println(client.state());
  }
}

void loop() {
  if (!client.connected()) {
    reconnect();
  } else {
    client.loop();
  }

  unsigned long now = millis();
  if (now - lastPublishMs >= publishIntervalMs) {
    lastPublishMs = now;
    publishLightState();
  }
}