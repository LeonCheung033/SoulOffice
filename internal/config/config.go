package config

import "gitee.com/dn-jinmin/tlog"

type Config struct {
	Name string
	Addr string
	Host string

	Mongo struct {
		User     string
		Password string
		Hosts    []string
		Port     int
		Database string
		Params   string
	}

	// JWT Token 配置
	Jwt struct {
		Secret string // 签名密钥
		Expire int64  // 过期时间（秒）
	}

	Tlog struct {
		Mode  tlog.LogMod // 运行模式
		Label string      // 加载日志输出的标签
	}

	Ws struct {
		Addr string
	}

	Langchain struct {
		URL    string
		APIKey string
	}

	// Upload 文件上传配置
	Upload struct {
		SavePath string // 文件保存路径
		Host     string // 文件访问主机地址
	}

	Redis struct {
		Addr string
	}
}
