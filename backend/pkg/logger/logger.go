package logger

import (
    "fmt"
    "io"
    "log"
    "os"
    "runtime"
    "strings"
    "time"
)

type LogLevel int

const (
    DEBUG LogLevel = iota
    INFO
    WARN
    ERROR
    FATAL
)

var levelNames = map[LogLevel]string{
    DEBUG: "DEBUG",
    INFO:  "INFO",
    WARN:  "WARN",
    ERROR: "ERROR",
    FATAL: "FATAL",
}

var currentLevel LogLevel = INFO
var stdLog *log.Logger

// Init 初始化日志
func Init(level string, logFile string) {
    var logWriter io.Writer = os.Stdout

    if logFile != "" {
        file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
        if err == nil {
            logWriter = io.MultiWriter(os.Stdout, file)
        }
    }

    switch strings.ToUpper(level) {
    case "DEBUG":
        currentLevel = DEBUG
    case "INFO":
        currentLevel = INFO
    case "WARN":
        currentLevel = WARN
    case "ERROR":
        currentLevel = ERROR
    default:
        currentLevel = INFO
    }

    stdLog = log.New(logWriter, "", 0)
}

// getCallerInfo 获取调用者信息
func getCallerInfo() string {
    pc, file, line, ok := runtime.Caller(2)
    if !ok {
        return "unknown"
    }
    funcName := runtime.FuncForPC(pc).Name()
    lastSlash := strings.LastIndex(file, "/")
    if lastSlash != -1 {
        file = file[lastSlash+1:]
    }
    lastDot := strings.LastIndex(funcName, ".")
    if lastDot != -1 {
        funcName = funcName[lastDot+1:]
    }
    return fmt.Sprintf("%s:%s:%d", file, funcName, line)
}

// logf 内部日志函数
func logf(level LogLevel, format string, v ...interface{}) {
    if currentLevel > level || stdLog == nil {
        return
    }
    timestamp := time.Now().Format("2006-01-02 15:04:05.000")
    caller := getCallerInfo()
    msg := fmt.Sprintf(format, v...)
    stdLog.Printf("%s [%s] %s - %s", timestamp, levelNames[level], caller, msg)
}

// Debug 调试日志
func Debug(format string, v ...interface{}) {
    logf(DEBUG, format, v...)
}

// Info 信息日志
func Info(format string, v ...interface{}) {
    logf(INFO, format, v...)
}

// Warn 警告日志
func Warn(format string, v ...interface{}) {
    logf(WARN, format, v...)
}

// Error 错误日志
func Error(format string, v ...interface{}) {
    logf(ERROR, format, v...)
}

// Fatal 致命日志
func Fatal(format string, v ...interface{}) {
    logf(FATAL, format, v...)
    os.Exit(1)
}

// Debugf 格式化调试日志
func Debugf(format string, v ...interface{}) {
    logf(DEBUG, format, v...)
}

// Infof 格式化信息日志
func Infof(format string, v ...interface{}) {
    logf(INFO, format, v...)
}

// Warnf 格式化警告日志
func Warnf(format string, v ...interface{}) {
    logf(WARN, format, v...)
}

// Errorf 格式化错误日志
func Errorf(format string, v ...interface{}) {
    logf(ERROR, format, v...)
}

// Debugln 简单调试日志
func Debugln(v ...interface{}) {
    logf(DEBUG, fmt.Sprint(v...))
}

// Infoln 简单信息日志
func Infoln(v ...interface{}) {
    logf(INFO, fmt.Sprint(v...))
}

// Warnln 简单警告日志
func Warnln(v ...interface{}) {
    logf(WARN, fmt.Sprint(v...))
}

// Errorln 简单错误日志
func Errorln(v ...interface{}) {
    logf(ERROR, fmt.Sprint(v...))
}

// Print 简单打印
func Print(v ...interface{}) {
    if stdLog != nil {
        stdLog.Print(v...)
    }
}

// Printf 简单格式化打印
func Printf(format string, v ...interface{}) {
    if stdLog != nil {
        stdLog.Printf(format, v...)
    }
}

// Println 简单打印换行
func Println(v ...interface{}) {
    if stdLog != nil {
        stdLog.Println(v...)
    }
}