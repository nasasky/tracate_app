-- ESP32 MQTT 管理平台数据库初始化脚本
-- 兼容标准 PostgreSQL 与 TimescaleDB

-- 1. 设备主表（记录设备元信息、在线状态与最新上报）
CREATE TABLE IF NOT EXISTS devices (
    device_id    VARCHAR(128) PRIMARY KEY,
    name         VARCHAR(128) NOT NULL DEFAULT '',
    device_type  VARCHAR(64)  NOT NULL DEFAULT 'esp32_light',
    online       BOOLEAN      NOT NULL DEFAULT FALSE,
    last_seen_at TIMESTAMPTZ,
    last_payload JSONB,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- 2. 设备时序遥测表
CREATE TABLE IF NOT EXISTS device_telemetry (
    time        TIMESTAMPTZ  NOT NULL,
    device_id   VARCHAR(128) NOT NULL REFERENCES devices(device_id) ON DELETE CASCADE,
    ao          INTEGER,
    light_pct   INTEGER,
    is_dark     BOOLEAN,
    do_val      INTEGER,
    raw_payload JSONB        NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_device_telemetry_device_time
    ON device_telemetry (device_id, time DESC);

-- 若部署的是 TimescaleDB，自动将 device_telemetry 转为超表
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_available_extensions WHERE name = 'timescaledb') THEN
        CREATE EXTENSION IF NOT EXISTS timescaledb;
        PERFORM create_hypertable('device_telemetry', 'time', if_not_exists => TRUE);
    END IF;
EXCEPTION
    WHEN OTHERS THEN
        RAISE NOTICE 'Skip TimescaleDB hypertable creation: %', SQLERRM;
END $$;

-- 3. IoT 下行控制指令审计表（后续 LOT/IoT 控制模块使用）
CREATE TABLE IF NOT EXISTS device_commands (
    id          BIGSERIAL    PRIMARY KEY,
    device_id   VARCHAR(128) NOT NULL REFERENCES devices(device_id) ON DELETE CASCADE,
    topic       VARCHAR(256) NOT NULL,
    payload     JSONB        NOT NULL,
    status      VARCHAR(32)  NOT NULL DEFAULT 'queued',
    error_msg   TEXT         NOT NULL DEFAULT '',
    ack_payload JSONB,
    acked_at    TIMESTAMPTZ,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

ALTER TABLE device_commands ADD COLUMN IF NOT EXISTS ack_payload JSONB;
ALTER TABLE device_commands ADD COLUMN IF NOT EXISTS acked_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_device_commands_device_created
    ON device_commands (device_id, created_at DESC);

-- 5. 多设备用户绑定与临时配网票据
CREATE TABLE IF NOT EXISTS user_devices (
    user_id    BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id  VARCHAR(128) NOT NULL REFERENCES devices(device_id) ON DELETE CASCADE,
    alias      VARCHAR(128) NOT NULL DEFAULT '',
    is_owner   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, device_id)
);

CREATE TABLE IF NOT EXISTS device_bind_tickets (
    token          VARCHAR(64)  PRIMARY KEY,
    user_id        BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    used_device_id VARCHAR(128) NOT NULL DEFAULT '',
    expires_at     TIMESTAMPTZ  NOT NULL,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- 4. 用户、角色、权限与动态菜单（RBAC）
CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL    PRIMARY KEY,
    username      VARCHAR(64)  NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    display_name  VARCHAR(128) NOT NULL DEFAULT '',
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS roles (
    id          BIGSERIAL    PRIMARY KEY,
    code        VARCHAR(64)  NOT NULL UNIQUE,
    name        VARCHAR(128) NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS menus (
    id          BIGSERIAL    PRIMARY KEY,
    parent_id   BIGINT       NOT NULL DEFAULT 0,
    code        VARCHAR(64)  NOT NULL UNIQUE,
    name        VARCHAR(128) NOT NULL,
    path        VARCHAR(128) NOT NULL DEFAULT '',
    icon        VARCHAR(64)  NOT NULL DEFAULT 'Menu',
    sort_order  INTEGER      NOT NULL DEFAULT 0,
    permission  VARCHAR(64)  NOT NULL DEFAULT '',
    visible     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id   BIGINT      NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    perm_code VARCHAR(64) NOT NULL,
    PRIMARY KEY (role_id, perm_code)
);

CREATE TABLE IF NOT EXISTS role_menus (
    role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    menu_id BIGINT NOT NULL REFERENCES menus(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, menu_id)
);
