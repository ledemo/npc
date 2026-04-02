package client

import (
	"encoding/json"
	"io"
	"log"
	"net"
	"github.com/ledemo/npc/protocol"
	"time"
)

const (
	heartbeatInterval = 10 * time.Second
	reconnectDelay    = 5 * time.Second
)

// Client 是 npc 客户端
type Client struct {
	clientID    string
	controlAddr string // nps 控制端口，如 1.2.3.4:8024
	tunnelAddr  string // nps 隧道数据端口，如 1.2.3.4:8025
}

func New(clientID, controlAddr, tunnelAddr string) *Client {
	return &Client{
		clientID:    clientID,
		controlAddr: controlAddr,
		tunnelAddr:  tunnelAddr,
	}
}

// Run 启动客户端，断线后自动重连
func (c *Client) Run() {
	for {
		log.Printf("[CLIENT] 连接控制服务器 %s …", c.controlAddr)
		conn, err := net.DialTimeout("tcp", c.controlAddr, 10*time.Second)
		if err != nil {
			log.Printf("[CLIENT] 连接失败: %v，%v 后重试", err, reconnectDelay)
			time.Sleep(reconnectDelay)
			continue
		}
		log.Printf("[CLIENT] 已连接")
		if err := c.runSession(conn); err != nil {
			log.Printf("[CLIENT] 会话断开: %v，%v 后重连", err, reconnectDelay)
		}
		time.Sleep(reconnectDelay)
	}
}

func (c *Client) runSession(conn net.Conn) error {
	defer conn.Close()

	// 发送注册消息
	regMsg, err := protocol.NewMessage(protocol.MsgRegister, protocol.RegisterPayload{
		ClientID: c.clientID,
	})
	if err != nil {
		return err
	}
	if err := protocol.WriteMessage(conn, regMsg); err != nil {
		return err
	}
	log.Printf("[CLIENT] 注册成功，client_id=%s", c.clientID)

	// 启动心跳协程
	stopHB := make(chan struct{})
	go c.heartbeat(conn, stopHB)
	defer close(stopHB)

	// 持续读取服务器消息
	for {
		msg, err := protocol.ReadMessage(conn)
		if err != nil {
			return err
		}
		switch msg.Type {
		case protocol.MsgTunnelReq:
			var req protocol.TunnelReqPayload
			if err := json.Unmarshal(msg.Payload, &req); err != nil {
				log.Printf("[CLIENT] 解析 TUNNEL_REQ 失败: %v", err)
				continue
			}
			go c.handleTunnelReq(req)
		default:
			log.Printf("[CLIENT] 收到未知消息类型: %s", msg.Type)
		}
	}
}

func (c *Client) heartbeat(conn net.Conn, stop <-chan struct{}) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()
	hbMsg, _ := protocol.NewMessage(protocol.MsgHeartbeat, nil)
	for {
		select {
		case <-ticker.C:
			if err := protocol.WriteMessage(conn, hbMsg); err != nil {
				return
			}
		case <-stop:
			return
		}
	}
}

// handleTunnelReq 处理服务端的隧道请求：连接内网目标 + 连接 nps 隧道端口，然后双向转发
func (c *Client) handleTunnelReq(req protocol.TunnelReqPayload) {
	log.Printf("[TUNNEL] 收到请求 tunnel_id=%s target=%s", req.TunnelID, req.TargetAddr)

	// 1. 连接内网目标
	targetConn, err := net.DialTimeout("tcp", req.TargetAddr, 10*time.Second)
	if err != nil {
		log.Printf("[TUNNEL] 连接内网目标 %s 失败: %v", req.TargetAddr, err)
		return
	}

	// 2. 连接 nps 隧道数据端口
	tunnelConn, err := net.DialTimeout("tcp", c.tunnelAddr, 10*time.Second)
	if err != nil {
		log.Printf("[TUNNEL] 连接隧道端口 %s 失败: %v", c.tunnelAddr, err)
		targetConn.Close()
		return
	}

	// 3. 发送 TUNNEL_ACK，携带 tunnel_id 和 client_id
	ackMsg, err := protocol.NewMessage(protocol.MsgTunnelAck, struct {
		TunnelID string `json:"tunnel_id"`
		ClientID string `json:"client_id"`
	}{
		TunnelID: req.TunnelID,
		ClientID: c.clientID,
	})
	if err != nil || protocol.WriteMessage(tunnelConn, ackMsg) != nil {
		log.Printf("[TUNNEL] 发送 TUNNEL_ACK 失败")
		targetConn.Close()
		tunnelConn.Close()
		return
	}

	log.Printf("[TUNNEL] tunnel_id=%s 开始转发", req.TunnelID)

	// 4. 双向转发
	done := make(chan struct{}, 2)
	go func() { io.Copy(tunnelConn, targetConn); done <- struct{}{} }() //nolint:errcheck
	go func() { io.Copy(targetConn, tunnelConn); done <- struct{}{} }() //nolint:errcheck
	<-done
	targetConn.Close()
	tunnelConn.Close()
	log.Printf("[TUNNEL] tunnel_id=%s 转发结束", req.TunnelID)
}
