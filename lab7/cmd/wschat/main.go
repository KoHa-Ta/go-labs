// Задание 6: чат на веб-сокетах (gorilla/websocket).
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Для лабораторной разрешаем любой Origin. В проде это нужно ограничить!
	CheckOrigin: func(r *http.Request) bool { return true },
}

// ---------- Hub ----------

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
	name string
}

// Hub — единственная горутина, владеющая списком клиентов (без мьютексов).
type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan []byte
}

func newHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte, 64),
	}
}

func (h *Hub) run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = true
			h.sendAll([]byte("* " + c.name + " вошёл в чат"))
		case c := <-h.unregister:
			if h.clients[c] {
				delete(h.clients, c)
				close(c.send)
				h.sendAll([]byte("* " + c.name + " вышел из чата"))
			}
		case msg := <-h.broadcast:
			h.sendAll(msg)
		}
	}
}

func (h *Hub) sendAll(msg []byte) {
	for c := range h.clients {
		select {
		case c.send <- msg:
		default: // клиент не успевает читать — отключаем
			delete(h.clients, c)
			close(c.send)
		}
	}
}

// ---------- Клиент: две горутины на соединение ----------

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		msg := fmt.Sprintf("[%s] %s: %s", time.Now().Format("15:04:05"), c.name, data)
		c.hub.broadcast <- []byte(msg)
	}
}

func (c *Client) writePump() {
	defer c.conn.Close()
	for msg := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			return
		}
	}
	c.conn.WriteMessage(websocket.CloseMessage, []byte{})
}

func serveWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade:", err)
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "гость-" + r.RemoteAddr
	}
	c := &Client{hub: hub, conn: conn, send: make(chan []byte, 32), name: name}
	hub.register <- c
	go c.writePump()
	go c.readPump()
}

// ---------- Простая HTML-страница-клиент ----------

const page = `<!doctype html>
<html lang="ru"><head><meta charset="utf-8"><title>Go WebSocket чат</title>
<style>
body{font-family:sans-serif;max-width:640px;margin:2rem auto;padding:0 1rem}
#log{border:1px solid #888;height:320px;overflow-y:auto;padding:.5rem;margin-bottom:.5rem;white-space:pre-wrap}
input{padding:.4rem} #msg{width:60%}
</style></head><body>
<h2>Чат</h2>
<div><input id="name" placeholder="Ваше имя"> <button id="join">Войти</button></div>
<div id="log"></div>
<input id="msg" placeholder="Сообщение" disabled> <button id="send" disabled>Отправить</button>
<script>
var ws, log = document.getElementById("log");
var msg = document.getElementById("msg"), send = document.getElementById("send");
function add(t){ log.textContent += t + "\n"; log.scrollTop = log.scrollHeight; }
document.getElementById("join").onclick = function(){
  var name = document.getElementById("name").value || "аноним";
  var proto = location.protocol === "https:" ? "wss://" : "ws://";
  ws = new WebSocket(proto + location.host + "/ws?name=" + encodeURIComponent(name));
  ws.onopen = function(){ msg.disabled = false; send.disabled = false; msg.focus(); };
  ws.onmessage = function(e){ add(e.data); };
  ws.onclose = function(){ add("— соединение закрыто —"); msg.disabled = true; send.disabled = true; };
};
function doSend(){ if(ws && msg.value){ ws.send(msg.value); msg.value = ""; } }
send.onclick = doSend;
msg.onkeydown = function(e){ if(e.key === "Enter") doSend(); };
</script></body></html>`

func main() {
	hub := newHub()
	go hub.run()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) { serveWS(hub, w, r) })

	log.Println("чат запущен: http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
