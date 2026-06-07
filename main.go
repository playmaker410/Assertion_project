// A notififcation system that send sms and email
// Using the knowledge of assertion to do this.

package main

import (
	"fmt"
)

type Sms struct {
	Phone_No string
	Msg      string
}

type Email struct {
	To      string
	Subject string
	Body    string
}

type Push struct {
	Device_ID string
	Title     string
	Body      string
}

func Send(val interface{}) {
	switch v := val.(type) {
	case Email:
		fmt.Printf("[Email] To : %s Subject : %s Body : %s", v.To, v.Subject, v.Body)
	case Sms:
		fmt.Printf("[SMS] to : %s Message: %s", v.Phone_No, v.Msg)

	case Push:
		fmt.Printf("[PUSH]  Device : %s Title: %s Body : %s ", v.Device_ID, v.Title, v.Body)

	default:
		fmt.Printf("[WARN] Unknown type : %T\n", val)
	}
}

func CountSms(items []interface{}) int {
	count := 0
	for _, val := range items {
		if _, ok := val.(Sms); ok {
			count++
		}

	}
	return count

}

func main() {
	notifications := []interface{}{
		Email{To: "odinakaoshim@gmail.com", Subject: "Greetings", Body: "Thanks for Always int part of us "},
		Sms{Phone_No: "09072324110", Msg: "Thanks for reaching out  to our customer care"},
		Push{Device_ID: "A15", Title: "New Message", Body: "3 Unread"},
		Sms{Phone_No: "09072324110", Msg: "Thanks for reaching out  to our customer care"}, // sms has two notif
		432, // compile error because the switch doesnt specify
	}

	fmt.Println("===Print here ====")
	for _, ok := range notifications {
		Send(ok)
	}
	fmt.Printf("\nSMS count: %d\n", CountSms(notifications))
}
