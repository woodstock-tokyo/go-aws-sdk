package secretsmanager

import (
	"context"
	"encoding/json"
	"errors"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// GetSecretResponse response for get secret
type GetSecretResponse struct {
	SecretValue map[string]string
	Error       error
}

// Context context includes region
type serviceContext struct {
	region string
}

// Service service includes context and credentials
type Service struct {
	context      *serviceContext
	accessKey    string
	accessSecret string
}

// NewService uses explicit credentials when both are provided.
// Empty credentials enable IAM web identity or the standard AWS credential chain.
func NewService(key, secret string) *Service {
	return &Service{
		context:      new(serviceContext),
		accessKey:    key,
		accessSecret: secret,
	}
}

// SetRegion set region
func (s *Service) SetRegion(region string) {
	s.context.check()
	s.context.region = region
}

// GetRegion get region
func (s *Service) GetRegion() string {
	return s.context.region
}

func (s *Service) awsConfig(ctx context.Context) (aws.Config, error) {
	if (s.accessKey == "") != (s.accessSecret == "") {
		return aws.Config{}, errors.New("both access key and secret key must be provided")
	}
	options := []func(*config.LoadOptions) error{config.WithRegion(s.GetRegion())}
	if s.accessKey != "" {
		options = append(options, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(s.accessKey, s.accessSecret, ""),
		))
	}
	cfg, err := config.LoadDefaultConfig(ctx, options...)
	if err != nil {
		return aws.Config{}, err
	}
	// Prefer workload identity over standard environment keys when the caller
	// has not explicitly requested static credentials.
	if s.accessKey == "" {
		roleARN := os.Getenv("AWS_ROLE_ARN")
		tokenFile := os.Getenv("AWS_WEB_IDENTITY_TOKEN_FILE")
		if roleARN != "" && tokenFile != "" {
			cfg.Credentials = aws.NewCredentialsCache(stscreds.NewWebIdentityRoleProvider(
				sts.NewFromConfig(cfg), roleARN, stscreds.IdentityTokenFile(tokenFile),
			))
		}
	}
	return cfg, nil
}

// GetSecretValue get secret value by secret id, secret id can be either ARN or secret name
func (s *Service) GetSecretValue(secretID string) (resp *GetSecretResponse) {
	resp = new(GetSecretResponse)
	ctx := context.Background()
	cfg, err := s.awsConfig(ctx)
	if err != nil {
		resp.Error = err
		return
	}
	input := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretID),
	}

	result, err := secretsmanager.NewFromConfig(cfg).GetSecretValue(ctx, input)
	if err != nil {
		resp.Error = err
		return
	}

	secretvalue := map[string]string{}
	err = json.Unmarshal([]byte(aws.ToString(result.SecretString)), &secretvalue)
	resp.SecretValue = secretvalue
	resp.Error = err
	return
}

// AsyncGetSecretValue async get secret value
func (s *Service) AsyncGetSecretValue(secretID string) (respchan chan<- *GetSecretResponse) {
	respchan = make(chan *GetSecretResponse)
	go func() {
		respchan <- s.GetSecretValue(secretID)
	}()
	return respchan
}

func (c *serviceContext) check() {
	if c == nil {
		panic("invalid context")
	}
}
