package pnpm

import (
	biutils "github.com/jfrog/build-info-go/build/utils"
	"github.com/jfrog/build-info-go/utils"
	"github.com/jfrog/jfrog-cli-core/v2/utils/tests"
	"github.com/jfrog/jfrog-client-go/utils/log"
	testsUtils "github.com/jfrog/jfrog-client-go/utils/tests"
	"github.com/stretchr/testify/assert"
	"os"
	"path/filepath"
	"testing"
)

const minimumWorkspacesPnpmVersion = "8.15"

func TestPnpmPackWorkspaces(t *testing.T) {

	pnpmVersion, executablePath, err := biutils.GetPnpmVersionAndExecPath(nil)
	assert.NoError(t, err)
	// In pnpm under v8 skip test
	if pnpmVersion.Compare(minimumWorkspacesPnpmVersion) > 0 {
		log.Info("Test skipped as this function in not supported in pnpm version " + pnpmVersion.GetVersion())
		return
	}

	tmpDir, createTempDirCallback := tests.CreateTempDirWithCallbackAndAssert(t)
	defer createTempDirCallback()

	pnpmProjectPath := filepath.Join("..", "..", "..", "tests", "testdata", "pnpm-workspaces")
	err = utils.CopyDir(pnpmProjectPath, tmpDir, true, nil)
	assert.NoError(t, err)

	cwd, err := os.Getwd()
	assert.NoError(t, err)
	chdirCallback := testsUtils.ChangeDirWithCallback(t, cwd, tmpDir)
	defer chdirCallback()

	packedFileNames, err := Pack([]string{"--workspaces", "--verbose"}, executablePath)
	assert.NoError(t, err)

	expected := []string{"module1-1.0.0.tgz", "module2-1.0.0.tgz"}
	assert.Equal(t, expected, packedFileNames)
}

func TestPnpmPack(t *testing.T) {

	_, executablePath, err := biutils.GetPnpmVersionAndExecPath(nil)
	assert.NoError(t, err)
	tmpDir, createTempDirCallback := tests.CreateTempDirWithCallbackAndAssert(t)
	defer createTempDirCallback()
	pnpmProjectPath := filepath.Join("..", "..", "..", "tests", "testdata", "pnpm-workspaces")
	err = utils.CopyDir(pnpmProjectPath, tmpDir, false, nil)
	assert.NoError(t, err)

	cwd, err := os.Getwd()
	assert.NoError(t, err)
	chdirCallback := testsUtils.ChangeDirWithCallback(t, cwd, tmpDir)
	defer chdirCallback()

	packedFileNames, err := Pack([]string{"--verbose"}, executablePath)
	assert.NoError(t, err)

	expected := []string{"pnpm-pack-test-1.0.0.tgz"}
	assert.Equal(t, expected, packedFileNames)
}
