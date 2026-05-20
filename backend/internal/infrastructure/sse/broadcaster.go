package sse

import (
	"sync"
)

type EventType string

const (
	EventInventoryUpdated    EventType = "inventory-updated"
	EventReservationExpired  EventType = "reservation-expired"
	EventReservationReleased EventType = "reservation-released"
)

type Event struct {
	Type    EventType
	Payload string
}

type Client struct {
	SessionID string
	Ch        chan Event
}

type Broadcaster struct {
	mu      sync.RWMutex
	clients map[*Client]struct{}
}

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{
		clients: make(map[*Client]struct{}),
	}
}

func (b *Broadcaster) Register(sessionID string) *Client {
	c := &Client{
		SessionID: sessionID,
		Ch:        make(chan Event, 64),
	}
	b.mu.Lock()
	b.clients[c] = struct{}{}
	b.mu.Unlock()
	return c
}

func (b *Broadcaster) Unregister(c *Client) {
	b.mu.Lock()
	delete(b.clients, c)
	b.mu.Unlock()
	close(c.Ch)
}

// BroadcastGlobal sends an event to every connected client.
func (b *Broadcaster) BroadcastGlobal(e Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for c := range b.clients {
		select {
		case c.Ch <- e:
		default:
		}
	}
}

// SendToSession sends an event only to clients with a matching session ID.
func (b *Broadcaster) SendToSession(sessionID string, e Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for c := range b.clients {
		if c.SessionID == sessionID {
			select {
			case c.Ch <- e:
			default:
			}
		}
	}
}
