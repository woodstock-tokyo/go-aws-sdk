package secretsmanager

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
)

func TestCredentialSelection(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "environment-key")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "environment-secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
	t.Setenv("AWS_CONFIG_FILE", t.TempDir()+"/absent")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", t.TempDir()+"/absent")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_DEFAULT_PROFILE", "")
	t.Setenv("AWS_ROLE_ARN", "arn:aws:iam::123456789012:role/test")
	t.Setenv("AWS_WEB_IDENTITY_TOKEN_FILE", t.TempDir()+"/token")

	ctx := context.Background()
	svc := NewService("explicit-key", "explicit-secret")
	svc.SetRegion("ap-northeast-1")
	cfg, err := svc.awsConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	value, err := cfg.Credentials.Retrieve(ctx)
	if err != nil || value.AccessKeyID != "explicit-key" || cfg.Region != "ap-northeast-1" {
		t.Fatal("explicit credentials or region not preserved")
	}

	cfg, err = NewService("", "").awsConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Credentials.(*aws.CredentialsCache).IsCredentialsProvider(&stscreds.WebIdentityRoleProvider{}) {
		t.Fatal("expected web identity credentials to override environment keys")
	}

	t.Setenv("AWS_ROLE_ARN", "")
	t.Setenv("AWS_WEB_IDENTITY_TOKEN_FILE", "")
	cfg, err = NewService("", "").awsConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	value, err = cfg.Credentials.Retrieve(ctx)
	if err != nil || value.AccessKeyID != "environment-key" {
		t.Fatal("expected default credential chain")
	}
	if resp := NewService("partial-key", "").GetSecretValue("test"); resp.Error == nil {
		t.Fatal("expected incomplete credentials to fail")
	}
}
