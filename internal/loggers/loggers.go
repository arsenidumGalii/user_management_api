package loggers

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type Logger interface {
	LogFunc(func(http.ResponseWriter, *http.Request) error) func(http.ResponseWriter, *http.Request)
	LogDirOpen(string) error
	LogFileOpen(string) error
}

type FileLogger struct {
	logFileName string
	logFileDir  string
	logger      *slog.Logger
	file        *os.File
}

func NewFileLogger(dirName string, fileName string) *FileLogger {
	fl := new(FileLogger)
	fl.LogDirOpen(dirName)
	fl.LogFileOpen(fileName)
	return fl
}

// устанавливает имя файла для логов и создает его
func (fl *FileLogger) LogFileOpen(name string) error {
	salt := time.Now().Nanosecond()
	fl.logFileName = fmt.Sprintf("%s_%d.log", name, salt)
	file, err := os.OpenFile(filepath.Join(fl.logFileDir, fl.logFileName),
		os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		return fmt.Errorf("can not create file: %w", err)
	}
	fl.file = file
	fl.logger = slog.New(slog.NewTextHandler(file, &slog.HandlerOptions{AddSource: true}))
	return nil
}

// устанавливает имя директории и создает ее
func (fl *FileLogger) LogDirOpen(dir string) error {
	fl.logFileDir = dir
	err := os.MkdirAll(fl.logFileDir, 0755)
	if err != nil {
		return fmt.Errorf("can not create directory: %w", err)
	}
	return nil
}

// логирует функцию
func (fl *FileLogger) LogFunc(handleFunc func(http.ResponseWriter, *http.Request) error) func(http.ResponseWriter, *http.Request) {

	return func(rw http.ResponseWriter, req *http.Request) {
		fl.logger.Info("Get request", "request_method", req.Method, "request_url", req.URL.String())
		err := handleFunc(rw, req)
		if err != nil {
			fl.logger.Error("Error occured through handling", "error_text", err.Error())
			return
		}
		fl.logger.Info("Handling request is successed")
	}
}

func (fl *FileLogger) Close() {
	fl.file.Close()
}
