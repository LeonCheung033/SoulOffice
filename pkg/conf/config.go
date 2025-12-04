package conf

import (
	"fmt"
	"path"
	"strings"

	"github.com/spf13/viper"
)

type Loadhandler func(string, any) error

var (
	loaders = map[string]Loadhandler{
		".yaml": LoadFromYamlBytes,
	}
)

func MustLoad(file string, v any) {
	Load(file, v)
}

func Load(file string, v any) error {
	loader, ok := loaders[strings.ToLower(path.Ext(file))]
	if !ok {
		return fmt.Errorf("unsupported file extension: %s", path.Ext(file))
	}

	return loader(file, v)
}

// LoadFromYamlBytes 从指定的YAML文件路径加载配置并解析到目标结构体中
// 参数:
//
//	file: YAML配置文件的完整路径
//	v: 用于接收解析结果的目标结构体指针
//
// 返回值:
//
//	error: 如果文件读取或解析失败则返回错误，否则返回nil
func LoadFromYamlBytes(file string, v any) error {
	// 设置配置文件类型为YAML
	viper.SetConfigType("yaml")

	// 统一路径分隔符，将Windows风格的反斜杠替换为正斜杠
	file = strings.Replace(file, "\\", "/", -1)

	// 添加配置文件搜索路径，提取文件所在目录作为配置路径
	viper.AddConfigPath(file[:strings.LastIndex(file, "/")+1])

	// 提取文件名（不含扩展名）作为配置名称
	filename := file[strings.LastIndex(file, "/")+1 : strings.LastIndex(file, ".")]
	viper.SetConfigName(filename)

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return err
	}

	// 将配置解析到目标结构体中
	if err := viper.Unmarshal(v); err != nil {
		return err
	}

	return nil
}
