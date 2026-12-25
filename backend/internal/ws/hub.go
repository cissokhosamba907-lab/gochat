package ws

import (
	"context"
	"sort"
	"sync"
	"time"
)

type outbound struct {
	client *Client
	data   []byte
}

type RoomHub struct {
	roomID     string
	ctx        context.Context
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	unicast    chan outbound
}

func newRoomHub(ctx context.Context, roomID string) *RoomHub {
	return &RoomHub{
		roomID:     roomID,
		ctx:        ctx,
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client, 16),
		unregister: make(chan *Client, 16),
		unicast:    make(chan outbound, 16),
	}
}

// run is the single goroutine that owns the clients map. All mutations and
// all sends to client.send happen here, so no lock or closed-channel race is
// possible between registration, unregistration and broadcast.
func (rh *RoomHub) run() {
	for {
		select {
		case client := <-rh.register:
			rh.clients[client] = true
			rh.broadcastEvent(SystemEvent{
				Type:      "user_joined",
				RoomID:    rh.roomID,
				UserID:    client.userID,
				Username:  client.username,
				CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
			})
			rh.broadcastPresence()
		case client := <-rh.unregister:
			if _, ok := rh.clients[client]; !ok {
				continue
			}
			delete(rh.clients, client)
			close(client.send)
			rh.broadcastEvent(SystemEvent{
				Type:      "user_left",
				RoomID:    rh.roomID,
				UserID:    client.userID,
				Username:  client.username,
				CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
			})
			rh.broadcastPresence()
		case message := <-rh.broadcast:
			rh.broadcastLocal(message)
		case message := <-rh.unicast:
			if rh.clients[message.client] {
				rh.deliver(message.client, message.data)
			}
		case <-rh.ctx.Done():
			for client := range rh.clients {
				delete(rh.clients, client)
				close(client.send)
				if client.conn != nil {
					_ = client.conn.CloseNow()
				}
			}
			return
		}
	}
}

func (rh *RoomHub) broadcastEvent(event any) {
	data := marshalJSON(event)
	if data == nil {
		return
	}
	rh.broadcastLocal(data)
}

func (rh *RoomHub) broadcastLocal(data []byte) {
	if len(data) == 0 {
		return
	}
	for client := range rh.clients {
		rh.deliver(client, data)
	}
}

func (rh *RoomHub) deliver(client *Client, data []byte) {
	// Never block the room goroutine for a slow client: drop the event when
	// its send buffer is full. writePump's ping timeout will reap it.
	select {
	case client.send <- data:
	default:
	}
}

func (rh *RoomHub) broadcastPresence() {
	seen := make(map[string]struct{}, len(rh.clients))
	users := make([]PresenceUser, 0, len(rh.clients))
	for client := range rh.clients {
		if _, ok := seen[client.userID]; ok {
			continue
		}
		seen[client.userID] = struct{}{}
		users = append(users, PresenceUser{
			UserID:   client.userID,
			Username: client.username,
		})
	}
	sort.Slice(users, func(i, j int) bool {
		if users[i].Username != users[j].Username {
			return users[i].Username < users[j].Username
		}
		return users[i].UserID < users[j].UserID
	})
	data := marshalJSON(PresenceEvent{
		Type:   "presence",
		RoomID: rh.roomID,
		Users:  users,
	})
	if data != nil {
		rh.broadcastLocal(data)
	}
}

type Hub struct {
	mu     sync.Mutex
	rooms  map[string]*RoomHub
	ctx    context.Context
	cancel context.CancelFunc
	closed bool
	wg     sync.WaitGroup
}

func NewHub() *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	return &Hub{
		rooms:  make(map[string]*RoomHub),
		ctx:    ctx,
		cancel: cancel,
	}
}

func (h *Hub) getOrCreateRoom(roomID string) (*RoomHub, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, false
	}
	if roomHub, ok := h.rooms[roomID]; ok {
		return roomHub, true
	}
	roomHub := newRoomHub(h.ctx, roomID)
	h.rooms[roomID] = roomHub
	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		roomHub.run()
	}()
	return roomHub, true
}

// TrackConnection registers a websocket handler with the hub so Close waits
// for its client goroutines. Callers must call UntrackConnection when done.
func (h *Hub) TrackConnection() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return false
	}
	h.wg.Add(1)
	return true
}

func (h *Hub) UntrackConnection() {
	h.wg.Done()
}

func (h *Hub) Close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	h.cancel()
	h.mu.Unlock()
	h.wg.Wait()
}
