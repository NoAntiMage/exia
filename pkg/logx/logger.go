package logx

import (
	"fmt"
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var once sync.Once

func Init() {
	once.Do(func() {
		LOG = NewLogger()
	})
}

var LOG *zap.Logger

func GetLogger() *zap.SugaredLogger {
	if LOG == nil {
		fmt.Println("please init logger")
	}
	return LOG.Sugar()
}

func NewLogger() *zap.Logger {
	// 创建一个核心配置
	core := zapcore.NewTee(
		zapcore.NewCore(consoleEncoder(), consoleWriter(), zapcore.DebugLevel),
		zapcore.NewCore(fileEncoder(), fileWriter(), zapcore.InfoLevel),
	)

	// 添加调用者和堆栈跟踪
	logger := zap.New(core,
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)

	return logger
}

// consoleEncoder 返回一个用于终端输出的编码器
func consoleEncoder() zapcore.Encoder {
	return zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
}

// consoleWriter 返回一个用于终端输出的Writer
func consoleWriter() zapcore.WriteSyncer {
	return zapcore.AddSync(os.Stdout)
}

// fileEncoder 返回一个用于文件输出的编码器
func fileEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	return zapcore.NewJSONEncoder(encoderConfig)
}

// fileWriter 返回一个用于文件输出的Writer
func fileWriter() zapcore.WriteSyncer {
	// 打开文件，以便写入日志
	file, _ := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	return zapcore.AddSync(file)
}
