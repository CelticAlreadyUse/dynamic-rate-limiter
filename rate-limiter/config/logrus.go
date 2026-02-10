package config

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewLogger(v *viper.Viper) *logrus.Logger {
	logger := logrus.New()

	
	logLevelStr := v.GetString("log.level")
	if logLevelStr == "" {
		logLevelStr = "info" 
	}

	level, err := logrus.ParseLevel(strings.ToLower(logLevelStr))
	if err != nil {
		
		tmp := logrus.New()
		tmp.Warnf("Invalid log.level '%s': %v → falling back to info", logLevelStr, err)
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	
	if v.GetString("app.env") == "production" ||
		v.GetBool("log.json") ||
		os.Getenv("LOG_JSON") == "true" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00", 
			PrettyPrint:     false,
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: "2006-01-02 15:04:05.000",
			FullTimestamp:   true,
			ForceColors:     true, 
		})
	}

	
	logFilePath := v.GetString("log.file")
	if logFilePath == "" {
		logFilePath = "logs/app.log"
	}

	
	if err := os.MkdirAll("logs", 0755); err != nil {
		logger.Warnf("Failed to create logs directory: %v", err)
	}

	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		logger.Warnf("Failed to open log file %s: %v → logging to stdout only", logFilePath, err)
		logger.SetOutput(os.Stdout)
	} else {
		logger.SetOutput(io.MultiWriter(os.Stdout, file))
	}

	
	logger.WithFields(logrus.Fields{
		"level":     logger.GetLevel().String(),
		"output":    logFilePath,
		"formatter": fmt.Sprintf("%T", logger.Formatter),
	}).Info("Logger initialized")

	return logger
}

type LogrusWriter struct {
	Logger *logrus.Logger
	Level  logrus.Level 
}

func NewLogrusWriter(logger *logrus.Logger, level ...logrus.Level) io.Writer {
	w := &LogrusWriter{Logger: logger}
	if len(level) > 0 {
		w.Level = level[0]
	} else {
		w.Level = logrus.InfoLevel
	}
	return w
}

func (w *LogrusWriter) Write(p []byte) (n int, err error) {
	msg := strings.TrimSpace(string(p))
	if msg == "" {
		return len(p), nil
	}

	
	w.Logger.Log(w.Level, msg)
	return len(p), nil
}