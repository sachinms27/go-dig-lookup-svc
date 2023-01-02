package log

import (
	"fmt"
	"gopkg.in/natefinch/lumberjack.v2"
	"net"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	grpczap "github.com/grpc-ecosystem/go-grpc-middleware/logging/zap"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	productionLogMode = "production"
	devLogMode        = "dev"
	consoleOutput     = "console"
	fileOutput        = "file"
)

// InitializeLogging initializes the logging facility
// This method will override the default logging for golang built-in logger and for gRPC.
func InitializeLogging(product string, component string, version string, environment string, _ config.Configuration) (Logger, error) {
	cfg := config.Detect()
	mode, _ := cfg.Setting(config.SettingLogMode, productionLogMode)
	logLevel := logLevel(cfg)

	var core zapcore.Core
	var zapEncoder zapcore.Encoder
	var logOutput string
	if mode == devLogMode {
		zapEncoder = zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
		logOutput, _ = cfg.Setting(config.SettingLogOutput, consoleOutput)
	} else {
		zapEncoderCfg := zap.NewProductionEncoderConfig()
		zapEncoderCfg.LevelKey = "Severity"
		zapEncoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder
		zapEncoderCfg.TimeKey = "Timestamp"
		zapEncoderCfg.EncodeTime = timeEncoder
		zapEncoderCfg.MessageKey = "Message"
		zapEncoderCfg.CallerKey = "Method"
		zapEncoderCfg.EncodeCaller = callerEncoder
		zapEncoderCfg.StacktraceKey = "StackTrace"
		zapEncoder = zapcore.NewJSONEncoder(zapEncoderCfg)
		logOutput, _ = cfg.Setting(config.SettingLogOutput, fileOutput)
	}

	if logOutput == consoleOutput {
		core = zapcore.NewCore(
			zapEncoder,
			zapcore.AddSync(os.Stdout),
			logLevel,
		)
	} else {
		logPath := fmt.Sprintf("/var/log/%s/%s.log", product, component)
		w := zapcore.AddSync(&lumberjack.Logger{
			Filename:   logPath,
			MaxSize:    10, // MB
			MaxBackups: 3,
			MaxAge:     28, // days
		})
		core = zapcore.NewCore(
			zapEncoder,
			w,
			logLevel,
		)
	}

	logger := zap.New(core)
	// +1 skip because we wrap zap calls with an extra layer
	logger = logger.WithOptions(zap.AddCaller(), zap.AddCallerSkip(1))

	executable, _ := os.Executable()
	wd, _ := os.Getwd()
	hostname, _ := os.Hostname()

	// Avoid polluting dev logs with unnecessary fields
	if mode != devLogMode {
		ipAddr := localIP()
		logger = logger.With(
			zap.String("ComponentName", component),
			zap.String("ComponentId", hostname),
			zap.String("ComponentInstanceIp", ipAddr),
			zap.String("Product", product),
			zap.String("Version", version),
			zap.String("Environment", environment),
		)
	}

	// TODO: Region, AvailabilityZone

	logger.Info("Starting",
		zap.String("Executable", executable),
		zap.String("WorkingDirectory", wd),
		zap.Int("UID", os.Getuid()),
		zap.Int("EUID", os.Geteuid()),
		zap.Int("GID", os.Getgid()),
		zap.Int("EGID", os.Getegid()),
	)

	replaceStdLogging(logger)

	return &zapLogger{wrapped: logger}, nil
}

// InitializeLoggingFromZapConfig initializes the logging facility from a zap config
//
// This method will override the default logging for golang built-in logger and for gRPC.
func InitializeLoggingFromZapConfig(logCfg zap.Config) (Logger, error) {
	// +1 skip because we wrap zap calls with an extra layer
	logger, err := logCfg.Build(zap.AddCallerSkip(1))
	if err != nil {
		return nil, err
	}

	replaceStdLogging(logger)

	return &zapLogger{wrapped: logger}, nil
}

var logInitOnce sync.Once

func replaceStdLogging(logger *zap.Logger) {
	// It only makes sense to override global logging once.  The first
	// initialized logging wins.  This also fixes race conditions in
	// unit testing flagged by -race option.
	logInitOnce.Do(func() {
		// Override default logging
		zap.RedirectStdLog(logger)
		grpczap.ReplaceGrpcLogger(logger)
	})
}

func timeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.UTC().Format("2006-01-02T15:04:05.000Z"))
}

func callerEncoder(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
	frames := runtime.CallersFrames([]uintptr{caller.PC})

	f, _ := frames.Next()
	enc.AppendString(f.Function + ":" + caller.TrimmedPath())
}

func localIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}

	for _, addr := range addrs {
		ipnet, ok := addr.(*net.IPNet)
		if ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			return ipnet.IP.String()
		}
	}

	return ""
}

func logLevel(cfg config.Configuration) zapcore.Level {
	setting, _ := cfg.Setting(config.SettingLogLevel, "")

	switch strings.ToLower(setting) {
	case "error":
		return zap.ErrorLevel
	case "warn":
		return zap.WarnLevel
	case "info":
		return zap.InfoLevel
	case "debug":
		return zap.DebugLevel
	default:
		// If not specified / invalid value, debug level
		return zap.DebugLevel
	}
}
