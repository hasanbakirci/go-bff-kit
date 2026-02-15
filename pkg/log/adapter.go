package log

import (
	"io"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
	"github.com/sirupsen/logrus"
)

// EchoAdapter adapts logrus to echo.Logger interface
type EchoAdapter struct {
	logger *logrus.Logger
	prefix string
}

func NewEchoAdapter(l *logrus.Logger) *EchoAdapter {
	return &EchoAdapter{logger: l}
}

func (l *EchoAdapter) Output() io.Writer {
	return l.logger.Out
}

func (l *EchoAdapter) SetOutput(w io.Writer) {
	l.logger.SetOutput(w)
}

func (l *EchoAdapter) Prefix() string {
	return l.prefix
}

func (l *EchoAdapter) SetPrefix(p string) {
	l.prefix = p
}

func (l *EchoAdapter) Level() log.Lvl {
	switch l.logger.Level {
	case logrus.DebugLevel:
		return log.DEBUG
	case logrus.WarnLevel:
		return log.WARN
	case logrus.ErrorLevel:
		return log.ERROR
	case logrus.InfoLevel:
		return log.INFO
	default:
		return log.INFO
	}
}

func (l *EchoAdapter) SetLevel(v log.Lvl) {
	switch v {
	case log.DEBUG:
		l.logger.SetLevel(logrus.DebugLevel)
	case log.WARN:
		l.logger.SetLevel(logrus.WarnLevel)
	case log.ERROR:
		l.logger.SetLevel(logrus.ErrorLevel)
	case log.INFO:
		l.logger.SetLevel(logrus.InfoLevel)
	default:
		l.logger.SetLevel(logrus.InfoLevel)
	}
}

func (l *EchoAdapter) SetHeader(h string) {
	// Not directly supported by logrus in the same way, ignored or could be stored
}

func (l *EchoAdapter) Print(i ...interface{}) {
	l.logger.Print(i...)
}

func (l *EchoAdapter) Printf(format string, args ...interface{}) {
	l.logger.Printf(format, args...)
}

func (l *EchoAdapter) Printj(j log.JSON) {
	l.logger.WithFields(logrus.Fields(j)).Print()
}

func (l *EchoAdapter) Debug(i ...interface{}) {
	l.logger.Debug(i...)
}

func (l *EchoAdapter) Debugf(format string, args ...interface{}) {
	l.logger.Debugf(format, args...)
}

func (l *EchoAdapter) Debugj(j log.JSON) {
	l.logger.WithFields(logrus.Fields(j)).Debug()
}

func (l *EchoAdapter) Info(i ...interface{}) {
	l.logger.Info(i...)
}

func (l *EchoAdapter) Infof(format string, args ...interface{}) {
	l.logger.Infof(format, args...)
}

func (l *EchoAdapter) Infoj(j log.JSON) {
	l.logger.WithFields(logrus.Fields(j)).Info()
}

func (l *EchoAdapter) Warn(i ...interface{}) {
	l.logger.Warn(i...)
}

func (l *EchoAdapter) Warnf(format string, args ...interface{}) {
	l.logger.Warnf(format, args...)
}

func (l *EchoAdapter) Warnj(j log.JSON) {
	l.logger.WithFields(logrus.Fields(j)).Warn()
}

func (l *EchoAdapter) Error(i ...interface{}) {
	l.logger.Error(i...)
}

func (l *EchoAdapter) Errorf(format string, args ...interface{}) {
	l.logger.Errorf(format, args...)
}

func (l *EchoAdapter) Errorj(j log.JSON) {
	l.logger.WithFields(logrus.Fields(j)).Error()
}

func (l *EchoAdapter) Fatal(i ...interface{}) {
	l.logger.Fatal(i...)
}

func (l *EchoAdapter) Fatalf(format string, args ...interface{}) {
	l.logger.Fatalf(format, args...)
}

func (l *EchoAdapter) Fatalj(j log.JSON) {
	l.logger.WithFields(logrus.Fields(j)).Fatal()
}

func (l *EchoAdapter) Panic(i ...interface{}) {
	l.logger.Panic(i...)
}

func (l *EchoAdapter) Panicf(format string, args ...interface{}) {
	l.logger.Panicf(format, args...)
}

func (l *EchoAdapter) Panicj(j log.JSON) {
	l.logger.WithFields(logrus.Fields(j)).Panic()
}

// Ensure interface compliance
var _ echo.Logger = (*EchoAdapter)(nil)
