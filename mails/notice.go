package mails

import "go.laravel.com/mail"

// Notice is the email behind every in-app notification.
type Notice struct {
	Title string
	Body  string
	URL   string
}

func (m Notice) Build() mail.Message {
	return mail.Message{
		Subject: m.Title,
		View:    "mails.notice",
		Data:    m,
	}
}
