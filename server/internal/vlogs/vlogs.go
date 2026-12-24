// 探针版：日志改 stdlib，不依赖本机 VictoriaLogs
package vlogs

import (
	"log"
	"time"
)

type Config struct {
	URL, User, Password, PasswordFile, Service, Env string
}

func Init(cfg Config)                              {}
func Log(level, msg string, fields map[string]any) { log.Printf("[%s] %s %v", level, msg, fields) }
func Infof(format string, args ...any)             { log.Printf(format, args...) }
func Warnf(format string, args ...any)             { log.Printf(format, args...) }
func Errorf(format string, args ...any)            { log.Printf(format, args...) }
func Flush(timeout time.Duration)                  {}
