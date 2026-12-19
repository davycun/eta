package http_tes

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/davycun/eta/cmd/server"
	"github.com/davycun/eta/pkg/common/config"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/gin-gonic/gin/binding"
)

var (
	LoginToken  = constants.DefaultOpenApiFixedToken
	TransferKey = "8eadb267efd6e860"
)

func initServer() error {
	confFile, err := findFile(filepath.Join(".local", "config_local.yml"))
	if err != nil {
		return err
	}
	// 与 server.readConfig 保持相同的 JSON 校验。不能再次运行 InitConfig，否则会按空的 CLI 参数重载配置。
	binding.EnableDecoderDisallowUnknownFields = true
	destConfig := config.LoadConfig(confFile, nil)
	return server.CallSpecialLifeCycleWithConfig(destConfig,
		server.InitPlugin, server.InitApplication,
		server.InitMiddleware, server.InitValidator,
		server.InitData, server.InitEntityConfigRouter,
		server.InitModules, server.InitMigrator, server.Migrate)
}

func findFile(filename string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, filename)
		if info, err := os.Stat(candidate); err == nil {
			if info.IsDir() {
				return "", fmt.Errorf("test config is a directory: %s", candidate)
			}
			return candidate, nil
		} else if !os.IsNotExist(err) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil || parent == dir {
			return "", fmt.Errorf("missing %s: see readme.md for local test setup", filename)
		}
		dir = parent
	}
}
