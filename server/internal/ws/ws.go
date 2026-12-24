// 最小 WebSocket 服务端实现（RFC 6455 子集）：握手、文本帧收发、ping/pong
// 只服务于本机扩展的指令通道，不处理扩展字段与压缩
package ws

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const acceptGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

const (
	OpText  = 1
	OpClose = 8
	OpPing  = 9
	OpPong  = 10

	maxPayload = 10 << 20
	// 单次写超时，防止对端停止读取时阻塞调用方
	writeTimeout = 5 * time.Second
)

// Conn 一条已升级的连接，读写非并发安全（写由内部加锁）
type Conn struct {
	conn net.Conn
	br   *bufio.Reader
	wmu  sync.Mutex
}

// Upgrade 校验握手头并返回已建立的连接
func Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return nil, errors.New("not a websocket request")
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		return nil, errors.New("missing Sec-WebSocket-Key")
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("hijack unsupported")
	}
	raw, buf, err := hijacker.Hijack()
	if err != nil {
		return nil, err
	}

	accept := acceptKey(key)
	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
	if _, err := buf.WriteString(resp); err != nil {
		raw.Close()
		return nil, err
	}
	if err := buf.Flush(); err != nil {
		raw.Close()
		return nil, err
	}
	return &Conn{conn: raw, br: buf.Reader}, nil
}

func acceptKey(key string) string {
	sum := sha1.Sum([]byte(key + acceptGUID))
	return base64.StdEncoding.EncodeToString(sum[:])
}

// SetReadDeadline 设置读超时，用于探测对端失活
func (c *Conn) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

// ReadMessage 读取一条完整消息，自动处理 ping/pong 与分片
func (c *Conn) ReadMessage() (int, []byte, error) {
	var opcode int
	var payload []byte

	for {
		fin, op, data, err := c.readFrame()
		if err != nil {
			return 0, nil, err
		}

		switch op {
		case OpClose:
			_ = c.WriteMessage(OpClose, nil)
			return 0, nil, io.EOF
		case OpPing:
			if err := c.WriteMessage(OpPong, data); err != nil {
				return 0, nil, err
			}
			continue
		case OpPong:
			continue
		}

		if opcode == 0 {
			opcode = op
		}
		payload = append(payload, data...)
		if len(payload) > maxPayload {
			return 0, nil, errors.New("payload too large")
		}
		if fin {
			return opcode, payload, nil
		}
	}
}

// readFrame 读取单个帧，返回 fin、opcode 与去掩码后的数据
func (c *Conn) readFrame() (bool, int, []byte, error) {
	head := make([]byte, 2)
	if _, err := io.ReadFull(c.br, head); err != nil {
		return false, 0, nil, err
	}

	fin := head[0]&0x80 != 0
	opcode := int(head[0] & 0x0f)
	masked := head[1]&0x80 != 0
	length := int(head[1] & 0x7f)

	switch length {
	case 126:
		ext := make([]byte, 2)
		if _, err := io.ReadFull(c.br, ext); err != nil {
			return false, 0, nil, err
		}
		length = int(binary.BigEndian.Uint16(ext))
	case 127:
		ext := make([]byte, 8)
		if _, err := io.ReadFull(c.br, ext); err != nil {
			return false, 0, nil, err
		}
		length = int(binary.BigEndian.Uint64(ext))
	}
	if length < 0 || length > maxPayload {
		return false, 0, nil, errors.New("invalid payload length")
	}

	// 客户端发来的帧必须带掩码
	if !masked {
		return false, 0, nil, errors.New("client frame not masked")
	}
	maskKey := make([]byte, 4)
	if _, err := io.ReadFull(c.br, maskKey); err != nil {
		return false, 0, nil, err
	}

	data := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(c.br, data); err != nil {
			return false, 0, nil, err
		}
		for i := range data {
			data[i] ^= maskKey[i%4]
		}
	}
	return fin, opcode, data, nil
}

// WriteMessage 发送一帧（服务端不加掩码）
func (c *Conn) WriteMessage(opcode int, payload []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()

	// 对端失活时写操作会一直阻塞，这里强制超时
	_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))

	head := make([]byte, 0, 10)
	head = append(head, 0x80|byte(opcode))

	switch n := len(payload); {
	case n < 126:
		head = append(head, byte(n))
	case n <= 0xffff:
		head = append(head, 126, 0, 0)
		binary.BigEndian.PutUint16(head[len(head)-2:], uint16(n))
	default:
		head = append(head, 127, 0, 0, 0, 0, 0, 0, 0, 0)
		binary.BigEndian.PutUint64(head[len(head)-8:], uint64(n))
	}

	buf := append(head, payload...)
	_, err := c.conn.Write(buf)
	return err
}

// Close 关闭底层连接
func (c *Conn) Close() error {
	return c.conn.Close()
}
