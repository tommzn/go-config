package s3_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/suite"
	s3config "github.com/tommzn/go-config/s3"
)

type S3ConfigTestSuite struct {
	suite.Suite
}

func TestS3ConfigTestSuite(t *testing.T) {
	suite.Run(t, new(S3ConfigTestSuite))
}

// unsetEnv removes an env var for the duration of the test; t.Setenv registers the restore.
func unsetEnv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	os.Unsetenv(key)
}

func (suite *S3ConfigTestSuite) TestS3ConfigSource() {

	awsRegion1 := "eu-central-1"
	configSource1, err := s3config.NewS3ConfigSource("no-bucket", "no-key", &awsRegion1)
	suite.Nil(err)
	config1, err1 := configSource1.Load()
	suite.NotNil(err1)
	suite.Nil(config1)

	configSource2, err := s3config.NewS3ConfigSourceFromEnv()
	if configSource2 == nil {
		suite.T().Skip("Skip S3 tests. Missing env vars GO_CONFIG_S3_BUCKET and GO_CONFIG_S3_KEY to access S3 for test.")
	}
	suite.Nil(err)
	suite.NotNil(configSource2)

	// Exercise the actual download/parse path when integration env vars are configured,
	// instead of only checking that the source was constructed.
	loadedConfig, loadErr := configSource2.Load()
	suite.NoError(loadErr)
	suite.NotNil(loadedConfig)
}

func (suite *S3ConfigTestSuite) TestS3ConfigSourceWithoutRegion() {

	unsetEnv(suite.T(), "AWS_REGION")

	configSource, err := s3config.NewS3ConfigSource("no-bucket", "no-key", nil)
	suite.Nil(err)
	suite.NotNil(configSource)

	cfg, err := configSource.Load()
	suite.NotNil(err)
	suite.Nil(cfg)
}

func (suite *S3ConfigTestSuite) TestS3ConfigSourceFromEnvMissingBucket() {

	suite.T().Setenv("AWS_REGION", "eu-central-1")
	unsetEnv(suite.T(), "GO_CONFIG_S3_BUCKET")
	unsetEnv(suite.T(), "GO_CONFIG_S3_KEY")

	source, err := s3config.NewS3ConfigSourceFromEnv()
	suite.NotNil(err)
	suite.Nil(source)
	suite.Contains(err.Error(), "GO_CONFIG_S3_BUCKET")
}

func (suite *S3ConfigTestSuite) TestS3ConfigSourceFromEnvMissingKey() {

	suite.T().Setenv("AWS_REGION", "eu-central-1")
	suite.T().Setenv("GO_CONFIG_S3_BUCKET", "some-bucket")
	unsetEnv(suite.T(), "GO_CONFIG_S3_KEY")

	source, err := s3config.NewS3ConfigSourceFromEnv()
	suite.NotNil(err)
	suite.Nil(source)
	suite.Contains(err.Error(), "GO_CONFIG_S3_KEY")
}
