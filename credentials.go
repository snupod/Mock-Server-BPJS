package main

// Registry kredensial milik "server BPJS": Cons ID, Secret Key, User Key,
// kredensial PCare, dan token yang diterbitkan untuk client/faskes.

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Client struct {
	Name      string `json:"name"`
	ConsID    string `json:"consId"`
	SecretKey string `json:"secretKey"`
	UserKey   string `json:"userKey"`
	PCareUser string `json:"pcareUser"`
	PCarePass string `json:"pcarePass"`
	PCareApp  string `json:"pcareApp"`
	PPKCode   string `json:"ppkCode"`
	CreatedAt string `json:"createdAt"`
}

type credentialRegistry struct {
	mu      sync.Mutex
	clients []Client
	tokens  map[string]bool
}

var credentials = &credentialRegistry{tokens: map[string]bool{}}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (c *credentialRegistry) add(cl Client) Client {
	c.mu.Lock()
	defer c.mu.Unlock()
	if cl.CreatedAt == "" {
		cl.CreatedAt = time.Now().Format(time.RFC3339)
	}
	c.clients = append(c.clients, cl)
	return cl
}

// issue membuat kredensial baru (Cons ID, Secret, User Key, PCare) untuk faskes/client.
func (c *credentialRegistry) issue(name string) Client {
	if strings.TrimSpace(name) == "" {
		name = fmt.Sprintf("client-%d", len(c.list())+1)
	}
	return c.add(Client{
		Name:      name,
		ConsID:    "MOCK" + strings.ToUpper(randHex(4)),
		SecretKey: randHex(16),
		UserKey:   "UK" + strings.ToUpper(randHex(8)),
		PCareUser: "pcare-" + randHex(3),
		PCarePass: randHex(8),
		PCareApp:  "095",
		PPKCode:   "MOCK" + strings.ToUpper(randHex(2)),
	})
}

func (c *credentialRegistry) list() []Client {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Client, len(c.clients))
	copy(out, c.clients)
	return out
}

func (c *credentialRegistry) byConsID(id string) (Client, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, cl := range c.clients {
		if cl.ConsID == id {
			return cl, true
		}
	}
	return Client{}, false
}

// validPCareAuth memeriksa header X-authorization: base64(user:pass:app).
func (c *credentialRegistry) validPCareAuth(h string) bool {
	raw, err := base64.StdEncoding.DecodeString(h)
	if err != nil {
		return false
	}
	parts := strings.Split(string(raw), ":")
	if len(parts) < 3 {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, cl := range c.clients {
		if cl.PCareUser == parts[0] && cl.PCarePass == parts[1] && cl.PCareApp == parts[2] {
			return true
		}
	}
	return false
}

func (c *credentialRegistry) issueToken() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := "TKN" + strings.ToUpper(randHex(8))
	c.tokens[t] = true
	return t
}

func (c *credentialRegistry) validToken(t string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.tokens[t]
}

func pcareAuthorization(cl Client) string {
	return base64.StdEncoding.EncodeToString([]byte(cl.PCareUser + ":" + cl.PCarePass + ":" + cl.PCareApp))
}
