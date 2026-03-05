package dummy

import "fmt"

type DummySender struct{}

func NewDummySender() *DummySender {
	return &DummySender{}
}

func (d *DummySender) Send(to string, message string) error {
	fmt.Println("📨 Dummy Notification")
	fmt.Println("To:", to)
	fmt.Println("Message:", message)
	return nil
}
