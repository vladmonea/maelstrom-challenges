package main

import (
	"encoding/json"
	"log"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"
)

func main() {
	messageIDs := []int{0}
	n := maelstrom.NewNode()
	n.Handle(
		"topology", func(msg maelstrom.Message) error {
			var body map[string]any
			if err := json.Unmarshal(msg.Body, &body); err != nil {
				return err
			}
			msgID := int(body["msg_id"].(float64))
			messageIDs = append(messageIDs, msgID)
			body["type"] = "topology_ok"
			delete(body, "topology")
			return n.Reply(msg, body)
		},
	)

	n.Handle("read", func(msg maelstrom.Message) error {
		var body map[string]any
		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}
		msgID := int(body["msg_id"].(float64))
		messageIDs = append(messageIDs, msgID)
		body["type"] = "read_ok"
		body["messages"] = messageIDs
		return n.Reply(msg, body)
	})

	n.Handle("broadcast", func(msg maelstrom.Message) error {
		var body map[string]any
		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}
		msgID := int(body["msg_id"].(float64))
		messageIDs = append(messageIDs, msgID)
		body["type"] = "broadcast_ok"
		delete(body, "message")
		return n.Reply(msg, body)
	})

	if err := n.Run(); err != nil {
		log.Fatal(err)
	}
}
