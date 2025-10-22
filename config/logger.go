package config

import (
	"log"
	"os"
)

// InitLogger membuat logger yang menulis ke file logs/app.log
func InitLogger() *log.Logger {
	file, err := os.OpenFile("logs/app.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}
	return log.New(file, "APP_LOG: ", log.LstdFlags)
}
