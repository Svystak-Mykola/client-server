package hub

import (
	"github.com/gorilla/websocket"
	"log"
	"net/http"
	"strings"
	"time"
)

type Message struct {
	Room   string
	Sender string
	Text   string
}
type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
}
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
	room string
	name string
	addr string
}

func New() *Hub {
	return &Hub{make(map[*Client]bool), make(chan *Client), make(chan *Client), make(chan Message)}
}
func (h *Hub) remove(c *Client) {
	if h.clients[c] {
		delete(h.clients, c)
		close(c.send)
		c.conn.Close()
		log.Printf("[WS] Клієнт %s покинув кімнату [%s]", c.addr, c.room)
	}
}
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = true
			log.Printf("[WS] Клієнт %s підключився до кімнати [%s]", c.addr, c.room)
		case c := <-h.unregister:
			h.remove(c)
		case m := <-h.broadcast:
			payload := []byte("[" + m.Room + "] " + m.Sender + ": " + m.Text)
			count := 0
			for c := range h.clients {
				if c.room == m.Room {
					select {
					case c.send <- payload:
						count++
					default:
						h.remove(c)
					}
				}
			}
			log.Printf("[HUB BROADCAST] Кімната [%s], повідомлення %q, клієнтів: %d", m.Room, m.Text, count)
		}
	}
}

var upgrader = websocket.Upgrader{ReadBufferSize: 1024, WriteBufferSize: 1024}

func (h *Hub) Connect(w http.ResponseWriter, r *http.Request) {
	room := strings.TrimSpace(r.URL.Query().Get("room"))
	if room == "" {
		room = "general"
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		name = r.RemoteAddr
	}
	if len(room) > 64 || len(name) > 80 {
		http.Error(w, "Room or name too long", 400)
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS] Upgrade: %v", err)
		return
	}
	c := &Client{h, conn, make(chan []byte, 256), room, name, r.RemoteAddr}
	h.register <- c
	go c.writePump()
	c.readPump()
}

const pongWait = 60 * time.Second
const pingPeriod = 40 * time.Second
const writeWait = 10 * time.Second

func (c *Client) readPump() {
	defer func() { c.hub.unregister <- c; c.conn.Close() }()
	c.conn.SetReadLimit(4096)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		log.Printf("[HEARTBEAT] Pong отримано: %s", c.addr)
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		kind, b, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		if kind != websocket.TextMessage {
			continue
		}
		text := strings.TrimSpace(string(b))
		if text != "" {
			c.hub.broadcast <- Message{c.room, c.name, text}
		}
	}
}
func (c *Client) writePump() {
	t := time.NewTicker(pingPeriod)
	defer t.Stop()
	defer c.conn.Close()
	for {
		select {
		case b, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, nil)
				return
			}
			if c.conn.WriteMessage(websocket.TextMessage, b) != nil {
				return
			}
		case <-t.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if c.conn.WriteMessage(websocket.PingMessage, nil) != nil {
				return
			}
			log.Printf("[HEARTBEAT] Ping надіслано: %s", c.addr)
		}
	}
}
