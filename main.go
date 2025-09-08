package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	conn     *websocket.Conn
	send     chan []byte
	username string
}

type Message struct {
	Type     string `json:"type"`
	Username string `json:"username"`
	Content  string `json:"content"`
	Time     string `json:"time"`
}

var clients = make(map[*Client]bool)
var broadcast = make(chan Message)
var mutex = make(chan struct{}, 1)

func main() {
	ip := getLocalIP()

	fmt.Println("🚀 Запуск Mini-Chat сервера...")
	fmt.Println("📍 Локальный доступ: http://localhost:8080")
	fmt.Println("🌐 Сетевой доступ:   http://" + ip + ":8080")
	fmt.Println("📱 Подключение с других устройств:")
	fmt.Println("   - Убедитесь, что устройства в одной Wi-Fi сети")
	fmt.Println("   - Откройте в браузере: http://" + ip + ":8080")
	fmt.Println("==============================================")

	r := mux.NewRouter()

	r.HandleFunc("/ws", handleWebSocket)

	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))

	go handleMessages()

	log.Fatal(http.ListenAndServe(":8080", r))
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "localhost"
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "localhost"
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket error: %v", err)
		return
	}
	defer conn.Close()

	username := r.URL.Query().Get("username")
	if username == "" {
		timestamp := fmt.Sprintf("%d", time.Now().Unix())
		if len(timestamp) > 4 {
			username = "Гость" + timestamp[len(timestamp)-4:]
		} else {
			username = "Гость" + timestamp
		}
	}

	client := &Client{
		conn:     conn,
		send:     make(chan []byte, 256),
		username: username,
	}

	mutex <- struct{}{}
	clients[client] = true
	<-mutex

	log.Printf("👤 %s присоединился к чату", username)

	broadcast <- Message{
		Type:     "user_joined",
		Username: "Система",
		Content:  username + " присоединился к чату",
		Time:     time.Now().Format("15:04"),
	}

	go client.readPump()
	client.writePump()
}

func (c *Client) readPump() {
	defer func() {
		mutex <- struct{}{}
		delete(clients, c)
		<-mutex

		broadcast <- Message{
			Type:     "user_left",
			Username: "Система",
			Content:  c.username + " покинул чат",
			Time:     time.Now().Format("15:04"),
		}

		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		broadcast <- Message{
			Type:     "message",
			Username: c.username,
			Content:  string(message),
			Time:     time.Now().Format("15:04"),
		}
	}
}

func (c *Client) writePump() {
	defer c.conn.Close()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				return
			}

			err := c.conn.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				return
			}
		}
	}
}

func handleMessages() {
	for {
		msg := <-broadcast

		jsonMsg, err := json.Marshal(msg)
		if err != nil {
			continue
		}

		mutex <- struct{}{}
		for client := range clients {
			select {
			case client.send <- jsonMsg:
			default:
				close(client.send)
				delete(clients, client)
			}
		}
		<-mutex
	}
}
