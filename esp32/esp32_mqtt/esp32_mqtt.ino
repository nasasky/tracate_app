#include <WiFi.h>
#include <WebServer.h>
#include <Preferences.h>
#include <PubSubClient.h>

// ===================== 可选默认配置 =====================
// 若 NVS 中尚未配网，会优先尝试连接这里的 WiFi；
// 如果两者都留空，或连接超时（15 秒），设备会自动进入 SoftAP 配网热点模式！
const char* DEFAULT_WIFI_SSID = "NASASKY";
const char* DEFAULT_WIFI_PASSWORD = "NaSa98035216SKY";

// MQTT 服务器配置
const char* MQTT_HOST = "106.53.203.219";
const uint16_t MQTT_PORT = 1883;
const char* MQTT_USER = "";
const char* MQTT_PASSWORD = "";

// 可选：手动指定设备 ID（留空则自动基于 ESP32 芯片 MAC 生成唯一 ID，支持多设备直接烧录同一份固件）
const char* DEVICE_ID_OVERRIDE = "";

// 硬件引脚定义
const int LED_PIN = 2;        // 板载 LED（常见 DevKit 为 GPIO 2）
const int RESET_BTN_PIN = 0;  // 长按 5 秒重置配网（默认复用板载 BOOT 键 GPIO 0）
const int LIGHT_AO_PIN = 34;  // 光敏模块 AO（ADC1）
const int LIGHT_DO_PIN = -1;  // DO 未接设为 -1

// 上报与重连间隔
unsigned long publishIntervalMs = 2000;
const unsigned long RECONNECT_INTERVAL_MS = 3000;
const unsigned long WIFI_CONNECT_TIMEOUT_MS = 15000;
const unsigned long RESET_HOLD_MS = 5000;

// 常见 LM393 光敏模块为“越亮数值越低，越暗数值越高”
const bool INVERT_BRIGHTNESS = true;

// ===================== 运行态变量 =====================
Preferences prefs;
WebServer configServer(80);
WiFiClient espClient;
PubSubClient client(espClient);

String deviceId;
String mqttClientId;
String mqttTopicState;
String mqttTopicCmd;
String mqttTopicAck;
String mqttTopicBind;

String wifiSsid;
String wifiPass;
String pendingBindToken;

bool provisioningMode = false;
bool ledState = false;
unsigned long lastPublishMs = 0;
unsigned long lastReconnectMs = 0;
unsigned long btnPressStartMs = 0;
bool bindPublishedThisBoot = false;

// ===================== 工具函数 =====================
String computeDeviceId() {
  if (DEVICE_ID_OVERRIDE[0] != '\0') {
    return String(DEVICE_ID_OVERRIDE);
  }
  uint64_t chipId = ESP.getEfuseMac();
  char buf[32];
  snprintf(buf, sizeof(buf), "pawnest-%06llx", (unsigned long long)(chipId & 0xFFFFFFULL));
  return String(buf);
}

void initTopics() {
  deviceId = computeDeviceId();
  mqttClientId = deviceId;
  mqttTopicState = "device/" + deviceId + "/state";
  mqttTopicCmd = "device/" + deviceId + "/cmd";
  mqttTopicAck = "device/" + deviceId + "/ack";
  mqttTopicBind = "device/" + deviceId + "/bind";
}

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
  while (pos < (int)json.length() &&
         (json[pos] == ' ' || json[pos] == '\t' || json[pos] == '\r' || json[pos] == '\n')) {
    pos++;
  }
  int end = pos;
  if (end < (int)json.length() && json[end] == '-') end++;
  while (end < (int)json.length() && isDigit(json[end])) end++;
  if (end == pos || (end == pos + 1 && json[pos] == '-')) return false;
  out = json.substring(pos, end).toInt();
  return true;
}

// ===================== NVS 持久化 =====================
void loadConfig() {
  prefs.begin("pawnest", true);
  wifiSsid = prefs.getString("ssid", "");
  wifiPass = prefs.getString("pass", "");
  pendingBindToken = prefs.getString("bind_tok", "");
  prefs.end();

  if (wifiSsid.isEmpty() && DEFAULT_WIFI_SSID[0] != '\0') {
    wifiSsid = String(DEFAULT_WIFI_SSID);
    wifiPass = String(DEFAULT_WIFI_PASSWORD);
  }
}

void saveConfig(const String& ssid, const String& pass, const String& bindToken) {
  prefs.begin("pawnest", false);
  prefs.putString("ssid", ssid);
  prefs.putString("pass", pass);
  if (bindToken.length() > 0) {
    prefs.putString("bind_tok", bindToken);
  }
  prefs.end();
}

void clearBindToken() {
  pendingBindToken = "";
  prefs.begin("pawnest", false);
  prefs.remove("bind_tok");
  prefs.end();
}

void factoryReset() {
  Serial.println("[RESET] Clearing NVS WiFi & binding config...");
  prefs.begin("pawnest", false);
  prefs.clear();
  prefs.end();
  for (int i = 0; i < 6; i++) {
    digitalWrite(LED_PIN, i % 2 == 0 ? HIGH : LOW);
    delay(120);
  }
  ESP.restart();
}

void checkResetButton() {
  if (RESET_BTN_PIN < 0) return;
  if (digitalRead(RESET_BTN_PIN) == LOW) {
    if (btnPressStartMs == 0) {
      btnPressStartMs = millis();
    } else if (millis() - btnPressStartMs >= RESET_HOLD_MS) {
      factoryReset();
    }
  } else {
    btnPressStartMs = 0;
  }
}

// ===================== SoftAP 配网 Web 服务 =====================
const char PROVISION_HTML[] PROGMEM = R"rawliteral(
<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<title>PawNest 3D 配网</title>
<style>
  body { margin:0; font-family:system-ui,-apple-system,sans-serif; background:#f6f1e9; color:#2b241e; display:flex; align-items:center; justify-content:center; min-height:100vh; padding:16px; box-sizing:border-box; }
  .card { width:100%; max-width:360px; background:#fff; border:1px solid #e9dfd0; border-radius:20px; padding:24px; box-shadow:0 12px 30px rgba(92,72,50,.08); }
  h2 { margin:0 0 6px; font-size:20px; }
  p { margin:0 0 18px; font-size:13px; color:#7b6f63; }
  label { display:block; font-size:13px; font-weight:600; margin:12px 0 6px; }
  input { width:100%; padding:10px 12px; border-radius:10px; border:1px solid #dfd3c2; background:#faf7f2; box-sizing:border-box; font-size:14px; }
  button { width:100%; margin-top:20px; padding:12px; border:none; border-radius:12px; background:#2b241e; color:#fff; font-size:15px; font-weight:600; cursor:pointer; }
</style>
</head>
<body>
  <div class="card">
    <h2>PawNest 3D 设备配网</h2>
    <p>请输入家里 2.4G WiFi 与 App 生成的 5 分钟绑定码。</p>
    <form method="POST" action="/provision">
      <label>WiFi 名称 (SSID)</label>
      <input name="ssid" required placeholder="例如 MyHome-2.4G" />
      <label>WiFi 密码</label>
      <input name="password" type="password" placeholder="无密码可留空" />
      <label>绑定码 (bind_token，可选)</label>
      <input name="bind_token" placeholder="在 PawNest App 添加设备页生成" />
      <button type="submit">保存并重启联网</button>
    </form>
  </div>
</body>
</html>
)rawliteral";

void startProvisioningAP() {
  provisioningMode = true;
  String apName = "PawNest-" + deviceId.substring(deviceId.length() >= 6 ? deviceId.length() - 6 : 0);
  apName.toUpperCase();

  WiFi.mode(WIFI_AP);
  WiFi.softAP(apName.c_str());  // 开放配网热点，便于手机直连

  configServer.on("/", HTTP_GET, []() {
    configServer.send(200, "text/html; charset=utf-8", PROVISION_HTML);
  });

  configServer.on("/info", HTTP_GET, []() {
    String json = "{\"device_id\":\"" + deviceId + "\",\"mode\":\"provisioning\"}";
    configServer.send(200, "application/json", json);
  });

  configServer.on("/provision", HTTP_POST, []() {
    String ssid = "";
    String pass = "";
    String token = "";

    if (configServer.hasArg("plain") && configServer.arg("plain").startsWith("{")) {
      String body = configServer.arg("plain");
      extractJsonString(body, "ssid", ssid);
      extractJsonString(body, "password", pass);
      extractJsonString(body, "bind_token", token);
    } else {
      ssid = configServer.arg("ssid");
      pass = configServer.arg("password");
      token = configServer.arg("bind_token");
    }

    ssid.trim();
    token.trim();
    if (ssid.isEmpty()) {
      configServer.send(400, "application/json", "{\"ok\":false,\"error\":\"ssid required\"}");
      return;
    }

    saveConfig(ssid, pass, token);
    String resp = "{\"ok\":true,\"device_id\":\"" + deviceId + "\",\"msg\":\"saved, rebooting\"}";
    configServer.send(200, "application/json", resp);
    delay(800);
    ESP.restart();
  });

  configServer.begin();
  Serial.println("=== PROVISIONING MODE ===");
  Serial.print("Connect AP: ");
  Serial.println(apName);
  Serial.print("Open http://");
  Serial.println(WiFi.softAPIP());
}

// ===================== 传感器与 MQTT =====================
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
  if (!client.connected()) return;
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

void publishBindIfNeeded() {
  if (bindPublishedThisBoot || pendingBindToken.isEmpty() || !client.connected()) {
    return;
  }
  String body = "{\"bind_token\":\"" + pendingBindToken + "\",\"device_id\":\"" + deviceId + "\"}";
  Serial.print("Bind -> ");
  Serial.println(body);
  client.publish(mqttTopicBind.c_str(), body.c_str());
  bindPublishedThisBoot = true;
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

  // 若收到绑定确认 ACK，清理 NVS 中待绑定的 bind_token
  String topicStr = String(topic);
  if (topicStr == mqttTopicAck) {
    String ackCmd;
    if (extractJsonString(msg, "cmd", ackCmd) && ackCmd == "bind") {
      if (msg.indexOf("\"ok\":true") >= 0) {
        Serial.println("[BIND] Confirmed by server, clearing bind_token");
        clearBindToken();
      }
    }
    return;
  }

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
  } else if (cmd == "reset_wifi") {
    publishAck(cmdId, "reset_wifi", true, "resetting to AP mode");
    delay(300);
    factoryReset();
  } else {
    publishAck(cmdId, cmd.c_str(), false, "unsupported cmd");
  }
}

void reconnect() {
  unsigned long now = millis();
  if (now - lastReconnectMs < RECONNECT_INTERVAL_MS) return;
  lastReconnectMs = now;

  Serial.println("Connecting MQTT...");
  bool ok = (MQTT_USER[0] != '\0')
                ? client.connect(mqttClientId.c_str(), MQTT_USER, MQTT_PASSWORD)
                : client.connect(mqttClientId.c_str());

  if (ok) {
    Serial.println("MQTT connected");
    client.subscribe(mqttTopicCmd.c_str());
    client.subscribe(mqttTopicAck.c_str());
    publishBindIfNeeded();
  } else {
    Serial.print("MQTT connect failed, state: ");
    Serial.println(client.state());
  }
}

// ===================== 入口 =====================
void setup() {
  Serial.begin(115200);
  delay(800);

  pinMode(LED_PIN, OUTPUT);
  digitalWrite(LED_PIN, LOW);
  if (RESET_BTN_PIN >= 0) {
    pinMode(RESET_BTN_PIN, INPUT_PULLUP);
  }

  analogReadResolution(12);
  analogSetPinAttenuation(LIGHT_AO_PIN, ADC_11db);
  if (LIGHT_DO_PIN >= 0) {
    pinMode(LIGHT_DO_PIN, INPUT);
  }

  initTopics();
  loadConfig();

  Serial.print("Device ID: ");
  Serial.println(deviceId);

  if (wifiSsid.isEmpty()) {
    startProvisioningAP();
    return;
  }

  Serial.print("Connecting WiFi: ");
  Serial.println(wifiSsid);
  WiFi.mode(WIFI_STA);
  WiFi.begin(wifiSsid.c_str(), wifiPass.c_str());

  unsigned long startMs = millis();
  while (WiFi.status() != WL_CONNECTED && millis() - startMs < WIFI_CONNECT_TIMEOUT_MS) {
    delay(500);
    Serial.print(".");
    checkResetButton();
  }
  Serial.println();

  if (WiFi.status() != WL_CONNECTED) {
    Serial.println("WiFi connect timeout, entering SoftAP provisioning mode");
    startProvisioningAP();
    return;
  }

  Serial.print("WiFi connected, IP: ");
  Serial.println(WiFi.localIP());
  Serial.print("State Topic: ");
  Serial.println(mqttTopicState);
  Serial.print("Cmd Topic: ");
  Serial.println(mqttTopicCmd);

  client.setServer(MQTT_HOST, MQTT_PORT);
  client.setBufferSize(512);
  client.setCallback(mqttCallback);
}

void loop() {
  checkResetButton();

  if (provisioningMode) {
    configServer.handleClient();
    // 配网模式下 LED 慢闪提示
    if (millis() - lastPublishMs >= 600) {
      lastPublishMs = millis();
      ledState = !ledState;
      digitalWrite(LED_PIN, ledState ? HIGH : LOW);
    }
    return;
  }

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
