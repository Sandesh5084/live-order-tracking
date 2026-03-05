package service

type Sender interface {
	Send(to string, message string) error
}

type NotificationService struct {
	sender Sender
}
func NewNotificationService(sender Sender) *NotificationService {
    return &NotificationService{
        sender: sender,
    }
}

func (s *NotificationService) SendOrderCreatedNotification(orderID string, userID string) error {
	message := "Your order " + orderID + " has been created successfully"
	return s.sender.Send(userID, message)
}

func (s *NotificationService) SendOrderDeliveredNotification(orderID string, userID string) error {
	message := "Your order " + orderID + " has been delivered"
	return s.sender.Send(userID, message)
}
