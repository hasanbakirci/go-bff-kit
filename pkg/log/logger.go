package log

import (
	"os"

	runtime "github.com/banzaicloud/logrus-runtime-formatter"
	"github.com/sirupsen/logrus"
)

// SetupLogger initiates and returns a configured logrus.Logger
func SetupLogger() *logrus.Logger {
	//formatter := &logrus.TextFormatter{
	//	FullTimestamp: false,
	//	ForceColors:   true,
	//  TimestampFormat: "2006-01-02 15:04:05"
	//}
	jsonFormatter := &logrus.JSONFormatter{
		PrettyPrint:     false,
		TimestampFormat: "2006-01-02 15:04:05",
	}
	runtimeFormatter := &runtime.Formatter{
		ChildFormatter: jsonFormatter,
		Line:           true,
		Package:        true,
		File:           false,
		BaseNameOnly:   false,
	}
	logger := logrus.New()
	logger.SetFormatter(runtimeFormatter)
	logger.SetOutput(os.Stdout)
	logger.SetLevel(logrus.InfoLevel) // Default level

	return logger
}
