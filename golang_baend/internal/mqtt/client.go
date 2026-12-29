package mqttclient

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"esp32mq-backend/internal/config"
	"esp32mq-backend/internal/store"
	"esp32mq-backend/internal/ws"
)

type lightPayload struct {
	AO       *int  `json:"ao"`
	LightPct *int  `json:"light_pct"`
	IsDark   *bool `json:"is_dark"`
	DOVal    *int  `json:"do"`
}

type ackPayload struct {
	CmdID int64  `json:"cmd_id"`
	Cmd   string `json:"cmd"`
	OK    bool   `json:"ok"`
	Msg   string `json:"msg"`
}

type bindPayload struct {
	BindToken string `json:"bind_token"`
}

type Client struct {
	cfg    config.Config
	store  *store.Store
	hub    *ws.Hub
	client mqtt.Client
}

func New(cfg config.Config, st *store.Store, hub *ws.Hub) *Client {
	c := &Client{
		cfg:   cfg,
		store: st,
		hub:   hub,
	}

	opts := mqtt.NewClientOptions().
		AddBroker(cfg.MQTTBroker).
		SetClientID(cfg.MQTTClientID).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(3 * time.Second).
		SetKeepAlive(30 * time.Second).
		SetPingTimeout(10 * time.Second)

	if cfg.MQTTUser != "" {
		opts.SetUsername(cfg.MQTTUser)
		opts.SetPassword(cfg.MQTTPassword)
	}

	opts.OnConnect = func(mc mqtt.Client) {
		log.Printf("MQTT connected: %s", cfg.MQTTBroker)
		token := mc.Subscribe(cfg.MQTTStateTopic, 1, c.handleStateMessage)
		if token.Wait() && token.Error() != nil {
			log.Printf("MQTT subscribe %s error: %v", cfg.MQTTStateTopic, token.Error())
		} else {
			log.Printf("MQTT subscribed: %s", cfg.MQTTStateTopic)
		}

		ackToken := mc.Subscribe(cfg.MQTTAckTopic, 1, c.handleAckMessage)
		if ackToken.Wait() && ackToken.Error() != nil {
			log.Printf("MQTT subscribe %s error: %v", cfg.MQTTAckTopic, ackToken.Error())
		} else {
			log.Printf("MQTT subscribed: %s", cfg.MQTTAckTopic)
		}

		bindToken := mc.Subscribe(cfg.MQTTBindTopic, 1, c.handleBindMessage)
		if bindToken.Wait() && bindToken.Error() != nil {
			log.Printf("MQTT subscribe %s error: %v", cfg.MQTTBindTopic, bindToken.Error())
		} else {
			log.Printf("MQTT subscribed: %s", cfg.MQTTBindTopic)
		}
	}

	opts.OnConnectionLost = func(_ mqtt.Client, err error) {
		log.Printf("MQTT connection lost: %v", err)
	}

	c.client = mqtt.NewClient(opts)
	return c
}

func (c *Client) Connect() error {
	token := c.client.Connect()
	if !token.WaitTimeout(10 * time.Second) {
		return fmt.Errorf("mqtt connect timeout")
	}
	return token.Error()
}

func (c *Client) Disconnect() {
	if c.client != nil && c.client.IsConnected() {
		c.client.Disconnect(250)
	}
}

func (c *Client) IsConnected() bool {
	return c.client != nil && c.client.IsConnected()
}

func (c *Client) CommandTopic(deviceID string) string {
	return fmt.Sprintf(c.cfg.MQTTCmdTopicFmt, deviceID)
}

func (c *Client) PublishCommand(deviceID string, payload json.RawMessage) (string, error) {
	topic := c.CommandTopic(deviceID)
	if !c.IsConnected() {
		return topic, fmt.Errorf("mqtt broker not connected")
	}
	token := c.client.Publish(topic, 1, false, []byte(payload))
	if !token.WaitTimeout(5 * time.Second) {
		return topic, fmt.Errorf("mqtt publish timeout")
	}
	return topic, token.Error()
}

func (c *Client) handleBindMessage(_ mqtt.Client, msg mqtt.Message) {
	deviceID := parseDeviceIDFromTopic(msg.Topic(), "bind")
	if deviceID == "" {
		return
	}

	raw := msg.Payload()
	var req bindPayload
	if err := json.Unmarshal(raw, &req); err != nil || strings.TrimSpace(req.BindToken) == "" {
		c.publishBindAck(deviceID, false, "missing bind_token")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID, err := c.store.ConsumeBindTicketAndBind(ctx, req.BindToken, deviceID)
	if err != nil {
		log.Printf("MQTT bind failed (%s): %v", deviceID, err)
		c.publishBindAck(deviceID, false, err.Error())
		return
	}

	c.publishBindAck(deviceID, true, "bound")
	c.hub.Broadcast("device_bound", map[string]interface{}{
		"device_id": deviceID,
		"user_id":   userID,
	})
}

func (c *Client) publishBindAck(deviceID string, ok bool, msg string) {
	if !c.IsConnected() {
		return
	}
	payload, _ := json.Marshal(map[string]interface{}{
		"cmd": "bind",
		"ok":  ok,
		"msg": msg,
	})
	topic := fmt.Sprintf("device/%s/ack", deviceID)
	c.client.Publish(topic, 1, false, payload)
}

func (c *Client) handleAckMessage(_ mqtt.Client, msg mqtt.Message) {
	deviceID := parseDeviceIDFromTopic(msg.Topic(), "ack")
	if deviceID == "" {
		log.Printf("MQTT ignore ack topic without device_id: %s", msg.Topic())
		return
	}

	raw := msg.Payload()
	if !json.Valid(raw) {
		log.Printf("MQTT invalid ACK JSON from %s: %s", msg.Topic(), string(raw))
		return
	}

	var ack ackPayload
	if err := json.Unmarshal(raw, &ack); err != nil || ack.CmdID <= 0 {
		log.Printf("MQTT ACK without valid cmd_id from %s: %s", msg.Topic(), string(raw))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	errMsg := ""
	if !ack.OK {
		errMsg = ack.Msg
	}

	rec, err := c.store.UpdateCommandAck(ctx, ack.CmdID, ack.OK, errMsg, json.RawMessage(append([]byte(nil), raw...)))
	if err != nil {
		log.Printf("DB update command ack error (cmd_id=%d): %v", ack.CmdID, err)
		return
	}

	c.hub.Broadcast("command_ack", rec)
}

func (c *Client) handleStateMessage(_ mqtt.Client, msg mqtt.Message) {
	deviceID := parseDeviceIDFromTopic(msg.Topic(), "state")
	if deviceID == "" {
		log.Printf("MQTT ignore topic without device_id: %s", msg.Topic())
		return
	}

	raw := msg.Payload()
	if !json.Valid(raw) {
		log.Printf("MQTT invalid JSON from %s: %s", msg.Topic(), string(raw))
		return
	}

	var parsed lightPayload
	_ = json.Unmarshal(raw, &parsed)

	point := store.TelemetryPoint{
		Time:       time.Now().UTC(),
		DeviceID:   deviceID,
		AO:         parsed.AO,
		LightPct:   parsed.LightPct,
		IsDark:     parsed.IsDark,
		DOVal:      parsed.DOVal,
		RawPayload: json.RawMessage(append([]byte(nil), raw...)),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := c.store.SaveTelemetry(ctx, point); err != nil {
		log.Printf("DB save telemetry error (%s): %v", deviceID, err)
		return
	}

	c.hub.Broadcast("telemetry", point)
}

func parseDeviceIDFromTopic(topic, suffix string) string {
	// 匹配 device/<device_id>/<suffix>
	parts := strings.Split(topic, "/")
	if len(parts) >= 3 && parts[0] == "device" && parts[2] == suffix {
		return parts[1]
	}
	return ""
}
