package global

import (
	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// Loggers for different severity levels
var (
	Info  *logrus.Logger
	Error *logrus.Logger
	Fatal *logrus.Logger
)

// Database and cache clients
var (
	GormDB *gorm.DB
	RDB    *redis.Client
)

// Conf holds the application configuration loaded at startup
var Conf *Configuration
