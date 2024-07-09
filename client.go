package mppclient

import (
	"log"
	"net/url"

	"github.com/Hri7566/mpp-client-go/mpp"
	"github.com/gorilla/websocket"
)

type Client struct {
	Ws *websocket.Conn

	Uri   string
	Token string

	ServerTimeOffset int

	User          mpp.User
	ParticipantId string

	Channel mpp.Channel
	Ppl     map[string]mpp.Participant

	ConnectionTime     int
	ConnectionAttempts int

	DesiredChannelid       string
	DesiredChannelSettings mpp.ChannelSettings

	CanConnect bool

	NoteBuffer     []mpp.Note
	NoteBufferTime int

	Permissions any
	LoginInfo   mpp.LoginInfo
	AccountInfo mpp.AccountInfo
}

func NewClient(uri string, token string) *Client {
	url := url.URL{Scheme: "wss", Host: *addr}
	ws, _, err := websocket.DefaultDialer.Dial(url.String(), nil)

	if err != nil {
		log.Fatal("dial:", err)
	}

	defer ws.Close()

	return &Client{}
}
