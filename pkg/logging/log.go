package logging

import (
	"fmt"
	"io"
	"log"
	"os"
)

const (
	DEBUG = iota
	INFO
	WARNING
	ERROR
	CRITICAL
)

var levelNames = []string{
	"DEBUG",
	"INFO",
	"WARNING",
	"ERROR",
	"CRITICAL",
}

type Logger struct {
	printer *log.Logger
	level   int
}

var StdLog *Logger
var FileLog *Logger

func GetLogger() *Logger {
	if StdLog != nil {
		return StdLog
	}
	StdLog = &Logger{printer: log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lshortfile|log.LstdFlags)}
	return StdLog
}

func InitFileLogger(out io.Writer) {
	FileLog = &Logger{printer: log.New(out, "", log.Ldate|log.Ltime|log.Lshortfile|log.LstdFlags)}
}

func GetFileLogger() *Logger {
	if FileLog != nil {
		return FileLog
	} else {
		FileLog = &Logger{
			printer: log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lshortfile|log.LstdFlags),
		}
	}
	return FileLog
}

func (s *Logger) SetLevel(level string) {
	for i, v := range levelNames {
		if v == level {
			s.level = i
		}
	}
}

func (s *Logger) GetLevel() int {
	return s.level
}

func (s *Logger) Debug(args ...interface{}) {
	if s.level >= 0 {
		s.printer.Output(2, fmt.Sprintf("Debug: %v\n", args))
	}
}

func (s *Logger) Debugf(format string, args ...interface{}) {
	if s.level >= 0 {
		s.printer.Output(2, fmt.Sprintf(format, args...))
	}
}

func (s *Logger) Info(args ...interface{}) {
	if s.level >= 1 {
		s.printer.Output(2, fmt.Sprintf("Info: %v\n", args))
	}
}

func (s *Logger) Infof(format string, args ...interface{}) {
	if s.level >= 1 {
		s.printer.Output(2, fmt.Sprintf(format, args...))
	}
}

func (s *Logger) Warning(args ...interface{}) {
	if s.level >= 2 {
		s.printer.Output(2, fmt.Sprintf("Warning: %v\n", args))
	}
}

func (s *Logger) Warningf(format string, args ...interface{}) {
	if s.level >= 2 {
		s.printer.Output(2, fmt.Sprintf(format, args...))
	}
}

func (s *Logger) Error(args ...interface{}) {
	if s.level >= 3 {
		s.printer.Output(2, fmt.Sprintf("Error: %v\n", args))
	}
}

func (s *Logger) Errorf(format string, args ...interface{}) {
	if s.level >= 3 {
		s.printer.Output(2, fmt.Sprintf(format, args...))
	}
}

func (s *Logger) Critical(args ...interface{}) {
	if s.level >= 4 {
		s.printer.Output(2, fmt.Sprintf("Critical: %v\n", args))
	}
}

func (s *Logger) Criticalf(format string, args ...interface{}) {
	if s.level >= 4 {
		s.printer.Output(2, fmt.Sprintf(format, args...))
	}
}

func (s *Logger) Fatal(args ...interface{}) {
	s.printer.Output(2, fmt.Sprintf("Fatal: %v\n", args))
	os.Exit(1)
}

func (s *Logger) Fatalf(format string, args ...interface{}) {
	s.printer.Output(2, fmt.Sprintf(format, args...))
	os.Exit(1)
}
