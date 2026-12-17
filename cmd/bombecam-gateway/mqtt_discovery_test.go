package main

import (
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type commandClient struct {
	mqtt.Client
	commandHandler mqtt.MessageHandler
}

func (c *commandClient) Publish(string, byte, bool, interface{}) mqtt.Token { return nil }

func (c *commandClient) Subscribe(topic string, _ byte, handler mqtt.MessageHandler) mqtt.Token {
	if topic == mqttBaseTopic+"/+/+/set" {
		c.commandHandler = handler
	}
	return nil
}

type commandMessage struct {
	mqtt.Message
	reads int
}

func (*commandMessage) Topic() string { return mqttBaseTopic + "/camera/light/set" }

func (m *commandMessage) Payload() []byte {
	m.reads++
	return []byte("ON")
}

type droppedCommand struct {
	mqtt.Message
}

func (droppedCommand) Topic() string { return mqttBaseTopic + "/camera/light/set" }

func (droppedCommand) Payload() []byte {
	panic("a dropped command must not read its payload")
}

func subscribeCommands(t *testing.T) *commandClient {
	t.Helper()
	c := &commandClient{}
	(&haBridgeState{}).onConnect(c)
	if c.commandHandler == nil {
		t.Fatal("command callback was not subscribed")
	}
	return c
}

func TestMQTTCommandReleasesSlotAfterHandlerReturns(t *testing.T) {
	// Reserve all but one slot: a leaked slot fills the semaphore, and the
	// next command's payload is never read.
	for i := 0; i < cap(mqttCommandSlots)-1; i++ {
		mqttCommandSlots <- struct{}{}
	}
	t.Cleanup(func() {
		for len(mqttCommandSlots) > 0 {
			<-mqttCommandSlots
		}
	})
	c := subscribeCommands(t)
	for i := 0; i < 2; i++ {
		m := &commandMessage{}
		c.commandHandler(c, m)
		deadline := time.Now().Add(time.Second)
		for m.reads != 1 || len(mqttCommandSlots) != cap(mqttCommandSlots)-1 {
			if time.Now().After(deadline) {
				t.Fatalf("command %d: payload reads=%d, slots=%d", i+1, m.reads, len(mqttCommandSlots))
			}
			time.Sleep(time.Millisecond)
		}
	}
}

func TestMQTTCommandDropsWhenHandlersBusy(t *testing.T) {
	for i := 0; i < cap(mqttCommandSlots); i++ {
		mqttCommandSlots <- struct{}{}
	}
	t.Cleanup(func() {
		for len(mqttCommandSlots) > 0 {
			<-mqttCommandSlots
		}
	})
	c := subscribeCommands(t)
	done := make(chan struct{})
	go func() {
		c.commandHandler(c, droppedCommand{})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("command callback blocked when every handler slot was busy")
	}
	if got := len(mqttCommandSlots); got != cap(mqttCommandSlots) {
		t.Fatalf("a dropped command changed occupied slots: got %d, want %d", got, cap(mqttCommandSlots))
	}
}
