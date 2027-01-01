/*
 * Copyright (c) 2023 Clive Walkden <clivewalkden@gmail.com>
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
 * EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES
 * OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND
 * NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT
 * HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY,
 * WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
 * FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
 * OTHER DEALINGS IN THE SOFTWARE.
 */

package wasabi

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"wasabi-cleanup/internal/utils"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/spf13/viper"
)

// ValidateAWSProfileFiles verifies that the shared AWS config and credentials
// files exist before creating an S3 client or deleting any objects.
// If no profile is specified and both AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY
// are set, shared files are not required.
func ValidateAWSProfileFiles(homeDir, profile string) error {
	if profile == "" && os.Getenv("AWS_ACCESS_KEY_ID") != "" && os.Getenv("AWS_SECRET_ACCESS_KEY") != "" {
		return nil
	}

	configPath := os.Getenv("AWS_CONFIG_FILE")
	if configPath == "" {
		configPath = filepath.Join(homeDir, ".aws", "config")
	}

	credentialsPath := os.Getenv("AWS_SHARED_CREDENTIALS_FILE")
	if credentialsPath == "" {
		credentialsPath = filepath.Join(homeDir, ".aws", "credentials")
	}

	var problems []string
	for _, entry := range []struct {
		label string
		path  string
	}{
		{label: "AWS config", path: configPath},
		{label: "AWS credentials", path: credentialsPath},
	} {
		info, err := os.Stat(entry.path)
		if err != nil {
			if os.IsNotExist(err) {
				problems = append(problems, fmt.Sprintf("missing %s file: %s", entry.label, entry.path))
			} else {
				problems = append(problems, fmt.Sprintf("cannot access %s file %s: %v", entry.label, entry.path, err))
			}
			continue
		}
		if info.IsDir() {
			problems = append(problems, fmt.Sprintf("%s path is a directory, not a file: %s", entry.label, entry.path))
		}
	}

	if len(problems) > 0 {
		return fmt.Errorf("AWS prerequisite check failed: %s", strings.Join(problems, "; "))
	}

	return nil
}

func Client() *s3.Client {
	profile := viper.GetString("connection.profile")
	if err := ValidateAWSProfileFiles(utils.UserHome(), profile); err != nil {
		log.Fatal(err)
	}

	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) { //nolint:all
		return aws.Endpoint{ //nolint:all
			PartitionID:   "aws",
			URL:           viper.GetString("connection.url"),
			SigningRegion: viper.GetString("connection.region"),
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithSharedConfigProfile(profile), config.WithEndpointResolverWithOptions(customResolver)) //nolint:all
	if err != nil {
		log.Fatal(err)
	}

	return s3.NewFromConfig(cfg)
}
