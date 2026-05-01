package config

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Jwt struct {
		AccessSecret string
		AccessExpire int64
	}
	Redis redis.RedisConf
	Upload struct {
		Path           string
		MaxSize        int64
		AllowedTypes   []string
		MaxFiles       int
		URLPrefix      string
		StorageType    string
	}
	Qiniu struct {
		AccessKey   string
		SecretKey   string
		Bucket      string
		Domain      string
		TokenExpire int64
	}
}
