package database

import (
	"context"

	"repclub-api/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

type DynamoTables struct {
	Users       string
	Plans       string
	Memberships string
	Slots       string
	Bookings    string
	Payments    string
}

func NewDynamoDBClient(ctx context.Context, cfg *config.Config) (*dynamodb.Client, error) {
	loadOptions := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.AWSRegion),
	}

	accessKey := cfg.AWSAccessKeyID
	secretKey := cfg.AWSSecretAccessKey
	if cfg.DynamoEndpointURL != "" && accessKey == "" && secretKey == "" {
		// LocalStack/DynamoDB local use static placeholder credentials.
		accessKey = "test"
		secretKey = "test"
	}
	if accessKey != "" && secretKey != "" {
		loadOptions = append(loadOptions, awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			accessKey,
			secretKey,
			cfg.AWSSessionToken,
		)))
	}

	if cfg.DynamoEndpointURL != "" {
		resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			if service == dynamodb.ServiceID {
				return aws.Endpoint{URL: cfg.DynamoEndpointURL, HostnameImmutable: true}, nil
			}
			return aws.Endpoint{}, &aws.EndpointNotFoundError{}
		})
		loadOptions = append(loadOptions, awsconfig.WithEndpointResolverWithOptions(resolver))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, loadOptions...)
	if err != nil {
		return nil, err
	}

	return dynamodb.NewFromConfig(awsCfg), nil
}

func DynamoTableNames(cfg *config.Config) DynamoTables {
	return DynamoTables{
		Users:       cfg.DynamoUsersTable,
		Plans:       cfg.DynamoPlansTable,
		Memberships: cfg.DynamoMemberships,
		Slots:       cfg.DynamoSlotsTable,
		Bookings:    cfg.DynamoBookingsTable,
		Payments:    cfg.DynamoPaymentsTable,
	}
}
