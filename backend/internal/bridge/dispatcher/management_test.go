package dispatcher

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

type managementProviderFixture struct {
	configured  bool
	saveCalls   int
	verifyCalls int
	deleteCalls int
	order       []app.AIProviderChoice
}

func (f *managementProviderFixture) HasAIProviderCredential(
	_ context.Context,
	provider string,
) (bool, error) {
	return provider == "groq" && f.configured, nil
}

func (f *managementProviderFixture) SaveAIProviderCredential(
	_ context.Context,
	_ string,
	_ []byte,
) error {
	f.saveCalls++
	f.configured = true
	return nil
}

func (f *managementProviderFixture) DeleteAIProviderCredential(
	_ context.Context,
	_ string,
) error {
	f.deleteCalls++
	f.configured = false
	return nil
}

func (f *managementProviderFixture) VerifyAIProviderCredential(
	_ context.Context,
	provider string,
) (semantic.ProviderCredentialVerification, error) {
	f.verifyCalls++

	return semantic.ProviderCredentialVerification{
		Provider:      semantic.ProviderID(provider),
		StatusCode:    200,
		Authenticated: true,
	}, nil
}

func (f *managementProviderFixture) AIProviderFallbackOrder(
	_ context.Context,
) ([]app.AIProviderChoice, error) {
	if len(f.order) == 0 {
		return app.DefaultAIProviderFallbackOrder, nil
	}

	return f.order, nil
}

func (f *managementProviderFixture) SetAIProviderFallbackOrder(
	_ context.Context,
	order []app.AIProviderChoice,
) error {
	f.order = append([]app.AIProviderChoice{}, order...)
	return nil
}

func TestProviderManagementRequiresConfirmation(t *testing.T) {
	ctx := context.Background()

	fixture := &managementProviderFixture{}

	handlers := make(map[string]Handler)
	registerProviderManagement(handlers, fixture)

	requests := map[string]string{
		"settings.provider.save":   `{"provider":"groq","api_key":"Zml4dHVyZS1rZXk="}`,
		"settings.provider.verify": `{"provider":"groq"}`,
		"settings.provider.delete": `{"provider":"groq"}`,
		"settings.provider.order":  `{"order":["groq"]}`,
	}

	for action, request := range requests {
		t.Run(action, func(t *testing.T) {
			_, err := handlers[action](
				ctx,
				json.RawMessage(request),
			)

			if err == nil {
				t.Fatal("operation accepted without confirmation")
			}
		})
	}

	if fixture.saveCalls != 0 ||
		fixture.verifyCalls != 0 ||
		fixture.deleteCalls != 0 ||
		len(fixture.order) != 0 {
		t.Fatal("unconfirmed side effect")
	}
}

func TestProviderManagementDoesNotRevealCredentials(t *testing.T) {
	ctx := context.Background()

	fixture := &managementProviderFixture{}

	handlers := make(map[string]Handler)
	registerProviderManagement(handlers, fixture)

	result, err := handlers["settings.provider.save"](
		ctx,
		json.RawMessage(`{
			"provider": "groq",
			"api_key": "Zml4dHVyZS1rZXk=",
			"confirmed": true
		}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(raw), "fixture-key") ||
		strings.Contains(string(raw), "Zml4dHVyZS1rZXk=") ||
		strings.Contains(string(raw), "api_key") {

		t.Fatal("credential was exposed in result")
	}

	if fixture.saveCalls != 1 {
		t.Fatal("expected one credential save")
	}

	if fixture.verifyCalls != 0 {
		t.Fatal("saving a credential contacted the provider")
	}

	if _, exists := handlers["settings.provider.reveal"]; exists {
		t.Fatal("unexpected credential-reveal handler")
	}
}

func TestProviderManagementVerificationIsExplicit(t *testing.T) {
	fixture := &managementProviderFixture{
		configured: true,
	}

	handlers := make(map[string]Handler)
	registerProviderManagement(handlers, fixture)

	_, err := handlers["settings.provider.verify"](
		context.Background(),
		json.RawMessage(`{
			"provider": "groq",
			"confirmed": true
		}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	if fixture.verifyCalls != 1 {
		t.Fatal("expected one explicit verification")
	}
}
