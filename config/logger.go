package config

import (
	"log"
	"os"
)

func NewLogger() *log.Logger {
	return log.New(os.Stdout, "[REPCLUB] ", log.LstdFlags|log.Lshortfile)
}
