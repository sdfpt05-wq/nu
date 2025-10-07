package models

// OTAEventName event type
type OTAEventName string

const (
	// OTAEventInit ota init event
	OTAEventInit OTAEventName = "ota_init"
	// OTAEventACK ota ack
	OTAEventACK OTAEventName = "ota_ack"
	// OTAEventDNStart ota download start
	OTAEventDNStart OTAEventName = "ota_dn_start"
	// OTAEventDNStop ota download stop
	OTAEventDNStop OTAEventName = "ota_dn_stop"
	// OTAEventDone ota done
	OTAEventDone OTAEventName = "ota_done"
)

// OTAEvents valid ota events
var OTAEvents []OTAEventName = []OTAEventName{
	OTAEventInit,
	OTAEventACK,
	OTAEventDNStart,
	OTAEventDNStop,
	OTAEventDone,
}

// OTAEvent model
type OTAEvent struct {
	Model
	Name     OTAEventName `json:"name" gorm:"Column:name"`
	ClientID string       `json:"client_id" gorm:"Column:client_id"`
	Topic    string       `json:"topic" gorm:"Column:topic"`
	Payload  string       `json:"payload" gorm:"Column:payload"`
	Resolved bool         `json:"resolved" gorm:"Column:resolved"`
	Expired  bool         `json:"expired" gorm:"Column:expired"`
}

// IsValidOTAEventName checks ota event name
func IsValidOTAEventName(ev string) bool {
	for _, e := range OTAEvents {
		if string(e) == ev {
			return true
		}
	}

	return false
}

// OTAEventPayload event payload
type OTAEventPayload struct {
	Event OTAEventName `json:"ev"`
	ID    uint         `json:"id"`
}
