package value_migrations_tests

import (
	"os"
	"strings"
	"testing"

	"github.com/octopusdeploylabs/helm-migrate-values/pkg"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

var migrationTestCases = []struct {
	name         string
	vFrom        int
	vTo          int
	configPath   string
	expectedPath string
}{
	{
		"migrate from v1 to v2 with all values",
		1,
		2,
		"v1-allValues-initial.yaml",
		"to-v2-allValues-expected.yaml",
	},
	{
		"migrate from v1 to v2 with only required values",
		1,
		2,
		"v1-requiredValuesOnly-initial.yaml",
		"to-v2-requiredValuesOnly-expected.yaml",
	},
	{
		"migration from v2 to v3 with storageClassName set",
		2,
		3,
		"v2-storageClassNameSet-initial.yaml",
		"to-v3-storageClassNameSet-expected.yaml",
	},
	{
		"migration from v2 to v3 with volumeName set",
		2,
		3,
		"v2-volumeNameSet-initial.yaml",
		"to-v3-volumeNameSet-expected.yaml",
	},
	{
		"migration from v2 to v3 without storageClassName or volumeName set",
		2,
		3,
		"v2-noStorageClassOrVolumeNames-initial.yaml",
		"to-v3-noStorageClassOrVolumeNames-expected.yaml",
	},
	{
		"fail migration from v3 to v4 with NFS enabled",
		3,
		4,
		"v3-nfs-enabled-initial.yaml",
		"to-v4-nfs-enabled-fail.txt",
	},
	{
		"migration from v3 to v4 with NFS disabled by false value set",
		3,
		4,
		"v3-nfs-disabled-with-false-value-initial.yaml",
		"to-v4-nfs-disabled-with-false-value-expected.yaml",
	},
	{
		"migration from v3 to v4 with NFS disabled with no value set (values.yaml defaults)",
		3,
		4,
		"v3-nfs-disabled-with-no-value-initial.yaml",
		"to-v4-nfs-disabled-with-no-value-expected.yaml",
	},
}

func Test_ValuesMigrations_IntegrationTests(t *testing.T) {
	for _, tc := range migrationTestCases {
		t.Run(tc.name, func(t *testing.T) {

			req := require.New(t)

			config, err := loadConfigFromFile(tc.configPath)
			req.NoError(err, "error loading config")

			// if this is an explicit fail case
			if strings.HasSuffix(tc.expectedPath, "fail.txt") {
				//We are looking for the failure message in the migration error
				errorText, err := loadStringDataFromFile(tc.expectedPath)

				_, err = executeMigration(config, tc.vFrom, tc.vTo)

				req.Error(err, errorText)

			} else {

				expected, err := loadConfigFromFile(tc.expectedPath)

				req.NoError(err, "error loading expected values")
				result, err := executeMigration(config, tc.vFrom, tc.vTo)
				req.NoError(err, "error migrating values")

				req.EqualValues(expected, result, "expected values do not match result")
			}
		})
	}
}

func executeMigration(config map[string]interface{}, vFrom int, vTo int) (map[string]interface{}, error) {
	migrationsPath := "../value-migrations"
	return pkg.MigrateFromPath(config, vFrom, &vTo, migrationsPath, pkg.Logger{})
}

func loadConfigFromFile(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	config := make(map[string]interface{})
	err = yaml.Unmarshal(data, config)
	if err != nil {
		return nil, err
	}
	return config, nil
}

func loadStringDataFromFile(path string) (*string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	text := string(data)

	return &text, nil
}
