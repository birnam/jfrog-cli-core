package pnpm

import (
	"strings"

	gofrogcmd "github.com/jfrog/gofrog/io"
	"github.com/jfrog/jfrog-client-go/utils/errorutils"
)

// This method runs "pnpm config get" command and returns the value of the specified pnpm configuration.
// sample output:  user-agent=pnpm/8.15.9 npm/? node/v20.19.6 linux x64
func ConfigGet(pnpmFlags []string, confName, executablePath string) (string, error) {
	configGetCmdConfig := createConfigGetCmdConfig(executablePath, confName, pnpmFlags)
	output, err := gofrogcmd.RunCmdOutput(configGetCmdConfig)
	if err != nil {
		return "", errorutils.CheckError(err)
	}
	confValue := strings.TrimSpace(output)

	return confValue, nil
}

func createConfigGetCmdConfig(executablePath, confName string, splitFlags []string) *PnpmConfig {
	return &PnpmConfig{
		Pnpm:         executablePath,
		Command:      []string{"config", "get", confName},
		CommandFlags: splitFlags,
		StrWriter:    nil,
		ErrWriter:    nil,
	}
}
