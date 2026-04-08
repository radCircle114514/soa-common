package log

import (
	"io"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

var typeMap = map[string]logrus.Level{
	"Info":  logrus.InfoLevel,
	"Error": logrus.ErrorLevel,
	"Fatal": logrus.FatalLevel,
}

// GetLogFileName returns the log file path for the given level
// Creates the directory if it doesn't exist
func GetLogFileName(level string) string {
	folderPath := "./logs/" + level

	exist, err := os.Stat(folderPath)
	if exist == nil && err != nil {
		err := os.MkdirAll(folderPath, 0755)
		if err != nil {
			panic(err)
		}
	}
	// 获取当前时间，并格式化为"20060102"的形式
	now := time.Now().Format("20060102")
	return folderPath + "/" + level + "-" + now + ".log"
}

// InitLog creates and configures a logrus logger for the given level
func InitLog(level string) *logrus.Logger {
	mLog := logrus.New() //新建一个实例
	fileName := GetLogFileName(level)
	file, _ := os.OpenFile(fileName, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0777)
	mLog.SetOutput(io.MultiWriter(os.Stdout, file)) //设置输出类型
	mLog.SetReportCaller(true)                      //开启返回函数名和行号
	mLog.SetFormatter(&MyFormatter{})              //设置自定义的Formatter
	mLog.SetLevel(typeMap[level])                   //设置最低等级
	return mLog
}

// InitLogger initializes all loggers (Info, Error, Fatal)
func InitLogger() error {
	folderPath := "./logs"

	exist, err := os.Stat(folderPath)
	if exist == nil && err != nil {
		err := os.Mkdir(folderPath, 0755)
		if err != nil {
			return err
		}
	}
	return nil
}
