package logger

import (
	"log"
	"os"
)

func New(env string) *log.Logger {
	l := log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds|log.Lshortfile)
	if env == "prod" {
		l.SetFlags(log.LstdFlags | log.Lmicroseconds)
	}
	return l
}
