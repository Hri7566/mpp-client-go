package mpp

type MppChannel struct {
	Id       string             `json:"_id"`
	Id2      string             `json:"id"`
	Crown    MppCrown           `json:"crown"`
	Settings MppChannelSettings `json:"settings"`
}

type MppCrown struct {
	ParticipantId string  `json:"participantId"`
	UserId        string  `json:"userId"`
	StartPos      Vector2 `json:"startPos"`
	EndPos        Vector2 `json:"endPos"`
}

type MppChannelSettings struct {
	// TODO
}
