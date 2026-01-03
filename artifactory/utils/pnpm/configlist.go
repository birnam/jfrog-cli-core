package pnpm

import (
	"errors"
	gofrogcmd "github.com/jfrog/gofrog/io"
	"github.com/jfrog/jfrog-client-go/utils/errorutils"
	"io"
)

// This method runs "pnpm config list" command and returns the current pnpm configuration (calculated by all flags and .npmrc files).
// For more info see https://pnpm.io/package_json
func GetConfigList(pnpmFlags []string, executablePath string) (data []byte, err error) {
	pipeReader, pipeWriter := io.Pipe()
	defer func(pipeReader *io.PipeReader) {
		err = errors.Join(err, pipeReader.Close())
	}(pipeReader)

	pnpmFlags = append(pnpmFlags, "--json")
	configListCmdConfig := createConfigListCmdConfig(executablePath, pnpmFlags, pipeWriter)
	pnpmErrorChan := make(chan error, 1)
	go func() {
		pnpmErrorChan <- gofrogcmd.RunCmd(configListCmdConfig)
	}()

	data, err = io.ReadAll(pipeReader)
	if err != nil {
		return nil, errorutils.CheckError(err)
	}
	pnpmError := <-pnpmErrorChan
	if pnpmError != nil {
		return nil, errorutils.CheckError(pnpmError)
	}
	return data, nil
}

func createConfigListCmdConfig(executablePath string, splitFlags []string, pipeWriter *io.PipeWriter) *PnpmConfig {
	return &PnpmConfig{
		Pnpm:         executablePath,
		Command:      []string{"c", "ls"},
		CommandFlags: splitFlags,
		StrWriter:    pipeWriter,
		ErrWriter:    nil,
	}
}
