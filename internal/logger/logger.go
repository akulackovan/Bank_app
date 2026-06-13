package logger

import (
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

func InitLogger() {
	Log = logrus.New()
	Log.SetOutput(os.Stdout)

	Log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})

	logDir := "logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		Log.Fatal("Директория для логов не создана:", err)
	}

	logFile := filepath.Join(logDir, time.Now().Format("2006-01-02")+".log")
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		Log.Fatal("Ошибка при открытии файла лога:", err)
	}

	multiWriter := io.MultiWriter(os.Stdout, file)
	Log.SetOutput(multiWriter)

	Log.SetLevel(logrus.InfoLevel)
}

func GetLogger() *logrus.Logger {
	if Log == nil {
		InitLogger()
	}
	return Log
}
