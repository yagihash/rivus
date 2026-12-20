package main

import (
	"net/smtp"

	"rivuslab/lab"
)

func main() {
	c, _ := smtp.Dial(lab.Source())
	_ = c
}
