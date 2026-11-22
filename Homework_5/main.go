package main

import (
	"errors"
	"fmt"
)

var ErrEmptyMessage = errors.New("пустое сообщение")

type Notifier interface {
	Send(msg string) error
}

type BaseNotifier struct {
	Channel string
}

func (b BaseNotifier) Log() {
	fmt.Println("Sending notification via channel:", b.Channel)
}

type EmailNotifier struct {
	BaseNotifier
	Address string
}

func (e EmailNotifier) Send(msg string) error {
	if msg == "" {
		return ErrEmptyMessage
	}

	fmt.Printf("Канал: %s, получатель: %s, сообщение: %s\n",
		e.Channel, e.Address, msg)

	return nil
}

var _ Notifier = EmailNotifier{}

type PushNotifier struct {
	BaseNotifier BaseNotifier
	DeviceID     uint64
}

func (p PushNotifier) Send(msg string) error {
	if msg == "" {
		return ErrEmptyMessage
	}

	if p.DeviceID == 0 {
		return &SendError{
			Channel: p.BaseNotifier.Channel,
			Reason:  "не задан device id",
		}
	}

	fmt.Printf("Канал: %s, устройство: %d, сообщение: %s\n",
		p.BaseNotifier.Channel, p.DeviceID, msg)

	return nil
}

var _ Notifier = PushNotifier{}

type SendError struct {
	Channel string
	Reason  string
}

func (e *SendError) Error() string {
	return fmt.Sprintf("канал %s: %s", e.Channel, e.Reason)
}

var _ error = (*SendError)(nil)

type BrokenNotifier struct{}

func (BrokenNotifier) Send(string) error {
	panic("драйвер канала повреждён")
}

type Channel struct {
	Name   string
	Sender Notifier
}

func SafeSend(notifier Notifier, msg string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("паника при отправке: %v", r)
		}
	}()

	return notifier.Send(msg)
}

func Dispatch(all []Channel, msg string) []error {
	var failures []error

	for _, channel := range all {
		err := SafeSend(channel.Sender, msg)

		if err != nil {
			wrappedErr := fmt.Errorf("канал %s: %w", channel.Name, err)
			failures = append(failures, wrappedErr)
		}
	}

	return failures
}

func main() {
	email := EmailNotifier{
		BaseNotifier: BaseNotifier{Channel: "email"},
		Address:      "example@mail.ru",
	}

	push := PushNotifier{
		BaseNotifier: BaseNotifier{Channel: "push"},
		DeviceID:     123456,
	}

	// Сценарий 1. Ошибка одного отправителя не мешает остальным.
	channels := []Channel{
		{Name: "email", Sender: email},
		{Name: "broken", Sender: BrokenNotifier{}},
		{Name: "push", Sender: push},
	}

	failures := Dispatch(channels, "Заказ готов")

	for _, err := range failures {
		fmt.Println("Ошибка:", err)

		var sendErr *SendError
		if errors.As(err, &sendErr) {
			fmt.Println("Канал:", sendErr.Channel)
			fmt.Println("Причина:", sendErr.Reason)
		}

		if errors.Is(err, ErrEmptyMessage) {
			fmt.Println("Необходимо ввести текст сообщения")
		}
	}

	fmt.Println("Всего ошибок:", len(failures))

	// Сценарий 2. Пустое сообщение.

	emptyChannels := []Channel{
		{Name: "email", Sender: email},
		{Name: "push", Sender: push},
	}

	emptyFailures := Dispatch(emptyChannels, "")

	for _, err := range emptyFailures {
		fmt.Println("Ошибка:", err)

		if errors.Is(err, ErrEmptyMessage) {
			fmt.Println("Необходимо ввести текст сообщения")
		}
	}

	fmt.Println("Всего ошибок:", len(emptyFailures))

	// Сценарий 3. Push без DeviceID.

	pushWithoutID := PushNotifier{
		BaseNotifier: BaseNotifier{Channel: "push"},
		DeviceID:     0,
	}

	pushChannels := []Channel{
		{Name: "push", Sender: pushWithoutID},
	}

	pushFailures := Dispatch(pushChannels, "Новое уведомление")

	for _, err := range pushFailures {
		fmt.Println("Ошибка:", err)

		var sendErr *SendError
		if errors.As(err, &sendErr) {
			fmt.Println("Канал:", sendErr.Channel)
			fmt.Println("Причина:", sendErr.Reason)
		}
	}

	fmt.Println("Всего ошибок:", len(pushFailures))
}
