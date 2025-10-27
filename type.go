package logger

type LogType string
type LogLevel string

const (
	Api      LogType = "api"
	System   LogType = "system"
	Http     LogType = "http"
	Grpc     LogType = "grpc"
	Database LogType = "database"
	Other    LogType = "other"
	Consumer LogType = "consumer"
	Producer LogType = "producer"

	Info    LogLevel = "info"
	Warning LogLevel = "warn"
	Error   LogLevel = "error"
	Debug   LogLevel = "debug"
)
