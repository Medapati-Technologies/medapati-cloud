package events

import (
	"encoding/json"

	"github.com/nats-io/nats.go"

	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/utils"
)

func SubscribeToWorkflowEvents(nc *nats.Conn, onWorkflowStarted func(sharedevents.Event)) {
	sub, err := nc.Subscribe("events.workflow", func(msg *nats.Msg) {
		utils.InfoLogger.Println("Message arrived on events.workflow")
		utils.InfoLogger.Println("Raw message:", string(msg.Data))

		var evt sharedevents.Event
		if err := json.Unmarshal(msg.Data, &evt); err != nil {
			utils.ErrorLogger.Println("Failed to unmarshal event: ", err)
			return
		}

		utils.InfoLogger.Println("Parsed EventType is:", evt.EventType)

		if evt.EventType != "WorkflowStarted" {
			utils.InfoLogger.Println("EventType did not match WorkflowStarted, ignoring")
			return
		}

		utils.InfoLogger.Println("Received WorkflowStarted event")
		onWorkflowStarted(evt)
	})

	if err != nil {
		utils.ErrorLogger.Println("FAILED to subscribe to events.workflow: ", err)
		return
	}

	utils.InfoLogger.Println("Successfully subscribed to events.workflow, subscription active:", sub.IsValid())
}