# PawNest 3D · Maker Edition — 智能猫窝与 IoT 云边协同平台

> **给猫咪一个温暖的智能之家，给创客一套全栈开源的物联网样板工程。**

**PawNest 3D · Maker Edition** 是一款将 **模块化 3D 打印家居硬件** 与 **全栈 IoT 云边协同平台** 深度融合的智能猫窝产品方案。硬件采用北欧暖奶油原木美学与干湿分离结构设计；软件打通了 **ESP32 端侧 → MQTT → Go 时序后端 → PC Web 管理台 → Flutter 移动端** 全链路，具备实时遥测、双向控制与 ACK 回执闭环、RBAC 权限与动态菜单能力。

---

## 视觉预览（产品设计 & 软件界面）

### 1. 产品概念图（PawNest 3D · Maker Edition）

![PawNest 3D 主视觉概念图](docs/screenshots/product-hero.jpg)

### 2. 结构设计：干湿分离三视图与 3D 打印爆炸分件图

![PawNest 3D 干湿分离三视图与爆炸分件图](docs/screenshots/product-exploded.jpg)

<details>
<summary>展开查看 v1 初版爆炸结构图</summary>

![PawNest 3D v1 初版爆炸结构图](docs/screenshots/product-exploded-v1.jpg)

</details>

### 3. 软件界面预览

| Flutter 移动端（Android 实测截图） | PC Web 管理台（`http://localhost:5173/`） |
| :---: | :---: |
| <img src="docs/screenshots/app-login.png" alt="PawNest 3D Flutter 登录界面" width="260" /> | 暖奶油 + 原木棕 + 珊瑚粉主题：<br>• 双栏登录页（支持「产品实景 / 结构图解」切换）<br>• 仿机身 OLED 顶栏状态条（DB / MQTT / WS）<br>• 监控总览 KPI 卡片 + ECharts 光照双轴实时曲线<br>• 设备台账、IoT 指令与 ACK 回执、账号/角色/动态菜单 |

---

## 一、产品亮点（宣传核心卖点）

- **暖系家居美学，告别工业塑料感**
  奶油燕麦色哑光外壳搭配原木色蜂窝底座、S 型柔光 LED 灯带与正面 OLED 黑底微屏，自然融入现代客厅与卧室。
- **干湿分离 · 模块化 3D 打印**
  整机规划尺寸 `680 × 520 × 620 mm`，单块打印件 `< 256 mm`（适配主流桌面 3D 打印机），通过燕尾榫与 M4 铜螺母柱快拆拼装；左侧集成 2L 侧挂水循环饮水机与干粮仓，中间设防潮隔板实现干湿隔离。
- **多维感知 · 宠主安心看护**
  顶部透明亚克力观景穹顶 + 剑麻猫抓柱观察台，内置 **ESP32 Cassette 独立主控卡槽**、光敏环境感知、可扩展称重托盘（Load-cell）、温湿度及摄像头模块。
- **真闭环 IoT 控制，拒绝“发出去不管”**
  每条控制指令均经后端注入全局 `cmd_id`，追踪完整生命周期：`queued → sent → acked / failed / timeout`，设备执行后即时回传 ACK 并通过 WebSocket 实时刷新 PC/移动端状态。
- **企业级 RBAC 与动态菜单**
  PC 管理台内置 JWT 登录鉴权、账号管理、角色授权与**后端驱动的动态导航菜单**，支持超级管理员、运维操作员、只读访客等多角色协同。

---

## 二、总体技术架构

```mermaid
flowchart LR
    subgraph Device["硬件端 (ESP32 Cassette)"]
        S["光敏传感器 / LED / 扩展传感器"]
        MCU["ESP32 固件 (esp32_mqtt.ino)"]
        S <--> MCU
    end

    subgraph Broker["消息总线"]
        MQ["MQTT Broker (1883)"]
    end

    subgraph Server["服务端 (golang_baend)"]
        API["Go + Gin REST / WebSocket"]
        SUB["paho.mqtt 订阅与指令调度"]
        DB["PostgreSQL / TimescaleDB"]
        RBAC["JWT + RBAC + 动态菜单"]
        SUB <--> API
        SUB --> DB
        API <--> DB
        API <--> RBAC
    end

    subgraph Clients["多端交互"]
        WEB["PC Web (Vue 3 + Element Plus + ECharts)"]
        APP["移动端 (Flutter Material 3)"]
    end

    MCU -- "device/+/state (2s)" --> MQ
    MCU -- "device/+/ack" --> MQ
    MQ -- "device/<id>/cmd" --> MCU
    MQ <--> SUB
    API <-- "HTTP / WS (Bearer JWT)" --> WEB
    API <-- "HTTP (Bearer JWT)" --> APP
```

---

## 三、技术栈与仓库目录

| 模块 | 目录 | 核心技术 | 已落地能力 |
| :--- | :--- | :--- | :--- |
| **硬件固件** | `esp32/` | Arduino C++、WiFi、PubSubClient | 光敏 ADC 均值滤波上报、动态采样间隔调节、板载 LED 控制、JSON 指令解析与 `ack` 回执 |
| **后端服务** | `golang_baend/` | Go、Gin、paho.mqtt、pgx/v5、WebSocket、bcrypt、HS256 JWT | MQTT 遥测入库、在线心跳与指令超时检测、REST/WS API、RBAC 权限与动态菜单种子/CRUD |
| **PC Web** | `pc_web/` | Vue 3、Vite、TypeScript、Element Plus、ECharts、Axios | PawNest 3D 暖系双栏登录（实景/爆炸图切换）、监控总览与双 Y 轴实时曲线、设备台账、IoT 控制与 ACK、账号/角色/动态菜单管理 |
| **移动端** | `flutter_app/` | Flutter、Dart、Material 3、http | PawNest 3D 暖系登录页、服务器地址配置、设备在线与光照卡片、快捷/自定义指令下发与分色 ACK 历史 |

---

## 四、多设备接入与通信协议（Multi-Device Fleet）

本项目原生面向 **多设备并发接入与集中管理** 设计：每台设备使用唯一的 `device_id`（ESP32 固件留空 `DEVICE_ID_OVERRIDE` 时，启动后会自动基于芯片 **eFuse MAC** 生成唯一 ID，例如 `pawnest-a1b2c3`，**同一份固件可直接批量烧录多台设备**）；后端通过 MQTT 通配符自动发现并注册新设备。

- **MQTT Broker**：`tcp://106.53.203.219:1883`
- **上行遥测** `device/+/state`（每台设备独立路由，默认每 2 秒上报）
  ```json
  {"ao": 1264, "light_pct": 69, "is_dark": false, "led_on": false, "interval_ms": 2000}
  ```
- **下行控制** `device/<device_id>/cmd`（后端按目标设备精准路由并自动注入 `cmd_id`）
  ```json
  {"cmd": "led", "state": "on", "cmd_id": 12}
  {"cmd": "set_interval", "ms": 2000, "cmd_id": 13}
  {"cmd": "status", "cmd_id": 14}
  ```
- **控制回执** `device/+/ack`（自动回传 `device/<device_id>/ack` 并按 `cmd_id` 关联）
  ```json
  {"cmd_id": 12, "cmd": "led", "ok": true, "msg": "led on", "led_on": true, "interval_ms": 2000}
  ```
- **状态流转**：`queued` → `sent` → `acked` / `failed` / `timeout`（默认 10 秒未收到回执自动标记为 `timeout`）

### 用户配网与设备绑定（Consumer Onboarding）

- **SoftAP 配网**：ESP32 无 WiFi 配置、连接超时 15 秒、或长按板载 `BOOT` 键（GPIO 0）5 秒后，自动进入热点模式 **`PawNest-XXXXXX`**（LED 慢闪提示）。手机连接该热点后访问 `http://192.168.4.1/`（或由 Flutter App 调用 `POST http://192.168.4.1/provision`），下发 `ssid`、`password` 及 App 生成的 5 分钟绑定码 `bind_token`。
- **NVS 持久化与自动认领**：配置保存至 ESP32 NVS（`Preferences`），重启联网后自动向 `device/<device_id>/bind` 发送 `{"bind_token":"..."}`；后端校验通过后写入 `user_devices` 并回传 `ack`，设备自动清除 `bind_token`。
- **权限隔离**：`admin` 在 PC Web 查看全量设备；普通用户在 Flutter App **仅能查看和控制自己绑定的设备**，支持自定义别名（如「客厅猫窝」）与解绑。

---

## 五、技术路线图（Roadmap）

### Phase 1 · MVP 全栈闭环（已完成）
- 完成 ESP32 光敏采集 + MQTT 稳定重连与数据入库。
- 完成 Go 后端 + PostgreSQL/TimescaleDB 时序存储 + WebSocket 实时推送。
- 打通 `cmd` → `ack` → `timeout` 全状态指令闭环。
- 完成 PC Web 与 Flutter 移动端 PawNest 3D 品牌视觉重构。
- 落地 JWT 登录、账号管理、角色权限与动态菜单。

### Phase 2 · 硬件传感与执行器扩展（下一步）
- 接入 **温湿度（SHT30/DHT22）**、**称重模块（HX711 Load-cell）** 记录猫咪进食量与如厕/停留频次。
- 接入 **步进电机 / 螺杆出粮** 与 **水泵水位监测**，补齐远程喂食、缺水/缺粮告警。
- 接入 **正面 OLED 屏** 与 **S 型柔光 WS2812 灯带**，与云端亮度/夜间模式联动。
- 增加固件 OTA 升级（HTTP/HTTPS）与配网模式（BLE / SmartConfig）。

### Phase 3 · 规则引擎与智能化
- 后端新增 **场景联动规则引擎**（如：光线暗 + 猫咪进入 → 自动柔光照明；定时定量投喂）。
- 接入告警通知中心（微信推送 / 邮件 / App 推送）与数据导出报表。
- 探索 **ESP32-S3-CAM / RTSP** 轻量视频抓拍与猫咪健康行为识别（饮水频率、体重曲线异常提醒）。

### Phase 4 · 安全加固与商业化部署
- MQTT 开启 **账号密码 + TLS (8883)**，按设备签发独立凭证，杜绝越权发布。
- 后端替换生产级 `JWT_SECRET`、增加 Token 刷新/操作审计日志与多租户家庭空间隔离。
- Docker Compose / K8s 一键部署模板（Nginx + TimescaleDB + EMQX + Go 服务），支持 CI/CD 与监控告警。

---

## 六、快速启动

### 1. 数据库准备
本机若已安装 PostgreSQL，创建 `esp32mq` 数据库即可；或使用 Docker Compose 一键启动 TimescaleDB：

```powershell
cd golang_baend
docker compose up -d
```

> 后端启动时会自动执行 `sql/init.sql`（若检测到 TimescaleDB 扩展则自动创建超表），并幂等初始化默认角色、菜单与管理员账号 **`admin` / `admin123`**。

### 2. 启动 Go 后端

```powershell
cd golang_baend
# 按需参考 .env.example 设置环境变量（生产环境务必修改 JWT_SECRET）
go mod tidy
go run ./cmd/server
```

- 健康检查：`http://127.0.0.1:8080/api/v1/health`
- 登录接口：`POST /api/v1/auth/login`
- 设备与遥测：`GET /api/v1/devices`、`GET /api/v1/devices/:id/telemetry`
- 指令与回执：`POST/GET /api/v1/devices/:id/commands`
- 实时推送：`GET /api/v1/ws?token=<jwt>`
- 权限管理：`/api/v1/users`、`/api/v1/roles`、`/api/v1/roles/:id/grants`、`/api/v1/menus`

### 3. 启动 PC Web 管理台

```powershell
cd pc_web
npm install
npm run dev
```

访问 **http://localhost:5173/**，使用 **`admin` / `admin123`** 登录。

### 4. 运行 Flutter 移动端

```powershell
cd flutter_app
flutter pub get
flutter run
```

> Android 模拟器默认连接 `http://10.0.2.2:8080`；真机调试可在登录页右上角设置图标中修改为电脑局域网 IP。
