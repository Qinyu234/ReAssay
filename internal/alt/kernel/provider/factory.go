package provider

import (
	"context"
	"errors"
	"os"
	"strings"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/configuration"
	"reassay/internal/alt/kernel/secret"
)

type Factory struct {
	vault  *secret.Vault
	caller access.Caller
}

func NewFactory() *Factory {
	return &Factory{caller: access.Owner("local-owner")}
}

func NewFactoryWithVault(vault *secret.Vault, caller access.Caller) *Factory {
	return &Factory{vault: vault, caller: caller}
}

func (f *Factory) New(settings configuration.ProviderSettings) (Client, error) {
	switch settings.Provider {
	case "mock":
		return NewMock(), nil
	case "openai", "anthropic", "custom":
		if strings.TrimSpace(settings.BaseURL) == "" || strings.TrimSpace(settings.Model) == "" {
			return nil, errors.New("provider: endpoint and model are required")
		}
		client := &openAIClient{settings: settings}
		if settings.SecretRef.Name != "" {
			if f.vault == nil {
				return nil, errors.New("provider: secret vault is required")
			}
			client.resolveKey = func(ctx context.Context) (string, error) {
				return f.vault.ResolveForEgress(ctx, f.caller, settings.SecretRef, settings.BaseURL)
			}
		} else {
			client.resolveKey = func(ctx context.Context) (string, error) {
				if err := ctx.Err(); err != nil {
					return "", err
				}
				value := os.Getenv(settings.APIKeyEnv)
				if value == "" {
					return "", errors.New("provider: credential is unavailable")
				}
				return value, nil
			}
		}
		return client, nil
	default:
		return nil, errors.New("provider: unsupported provider")
	}
}
