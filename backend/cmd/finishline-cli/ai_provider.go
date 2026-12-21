package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/semantic"
)

func executeAIProvider(
	args []string,
	options cliOptions,
	stdout io.Writer,
	stderr io.Writer,
) error {
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}

	if len(args) == 0 ||
		args[0] == "help" ||
		args[0] == "--help" ||
		args[0] == "-h" {
		printAIProviderHelp(stdout)
		return nil
	}

	switch args[0] {
	case "list", "status":
		if len(args) != 1 {
			return errors.New("ai-provider list does not accept additional arguments")
		}

		return withApplication(options, func(
			ctx context.Context,
			application *app.Application,
		) error {
			return printAIProviderStatus(ctx, application, stdout)
		})

	case "set-key":
		if len(args) != 2 {
			return errors.New(
				"usage: ai-provider set-key <groq|openrouter|deepseek|huggingface>",
			)
		}

		provider, profile, err := lookupCLIProvider(args[1])
		if err != nil {
			return err
		}

		secret, err := readSecretFromConsole(
			stderr,
			fmt.Sprintf("Enter %s API key (input hidden): ", profile.Label),
		)
		if err != nil {
			return err
		}
		defer clear(secret)

		return withApplication(options, func(
			ctx context.Context,
			application *app.Application,
		) error {
			if err := application.SaveAIProviderCredential(
				ctx,
				string(provider),
				secret,
			); err != nil {
				return fmt.Errorf(
					"save encrypted %s credential: %w",
					profile.Label,
					err,
				)
			}

			configured, err := application.HasAIProviderCredential(
				ctx,
				string(provider),
			)
			if err != nil {
				return fmt.Errorf(
					"verify saved %s credential: %w",
					profile.Label,
					err,
				)
			}

			if !configured {
				return errors.New(
					"credential save did not produce a configured provider",
				)
			}

			_, err = fmt.Fprintf(
				stdout,
				"Saved %s API credential in encrypted local storage. The key was not displayed.\n",
				profile.Label,
			)

			return err
		})

	case "reveal-key":
		if len(args) != 3 ||
			args[2] != "--confirm-secret-output" {
			return errors.New(
				"usage: ai-provider reveal-key <provider> --confirm-secret-output",
			)
		}

		provider, profile, err := lookupCLIProvider(args[1])
		if err != nil {
			return err
		}

		return withApplication(options, func(
			ctx context.Context,
			application *app.Application,
		) error {
			secret, err := application.RevealAIProviderCredential(
				ctx,
				string(provider),
				true,
			)
			if err != nil {
				return fmt.Errorf(
					"reveal saved %s credential: %w",
					profile.Label,
					err,
				)
			}
			defer clear(secret)

			if len(secret) == 0 {
				return errors.New("saved API credential is empty")
			}

			if _, err := fmt.Fprintf(
				stdout,
				"%s API key (sensitive):\n",
				profile.Label,
			); err != nil {
				return err
			}

			n, err := stdout.Write(secret)
			if err != nil {
				return err
			}
			if n != len(secret) {
				return io.ErrShortWrite
			}

			_, err = fmt.Fprintln(stdout)
			return err
		})

	case "verify":
		if len(args) != 2 {
			return errors.New(
				"usage: ai-provider verify <groq|openrouter|deepseek|huggingface>",
			)
		}

		provider, profile, err := lookupCLIProvider(args[1])
		if err != nil {
			return err
		}

		return withApplication(options, func(
			ctx context.Context,
			application *app.Application,
		) error {
			result, err := application.VerifyAIProviderCredential(
				ctx,
				string(provider),
			)
			if err != nil {
				var providerError semantic.ProviderError

				if errors.As(err, &providerError) {
					return fmt.Errorf(
						"%s credential verification failed: %s",
						profile.Label,
						providerError.StatusText(),
					)
				}

				return fmt.Errorf(
					"verify saved %s credential: %w",
					profile.Label,
					err,
				)
			}

			if !result.Authenticated {
				return fmt.Errorf(
					"%s credential verification returned an unexpected unauthenticated result",
					profile.Label,
				)
			}

			_, err = fmt.Fprintf(
				stdout,
				"%s credential accepted by the provider (HTTP %d).\nNo inference request was made; no model-generation tokens were consumed.\n",
				profile.Label,
				result.StatusCode,
			)

			return err
		})

	case "remove-key":
		if len(args) != 2 {
			return errors.New(
				"usage: ai-provider remove-key <groq|openrouter|deepseek|huggingface>",
			)
		}

		provider, profile, err := lookupCLIProvider(args[1])
		if err != nil {
			return err
		}

		return withApplication(options, func(
			ctx context.Context,
			application *app.Application,
		) error {
			if err := application.DeleteAIProviderCredential(
				ctx,
				string(provider),
			); err != nil {
				return fmt.Errorf(
					"remove %s credential: %w",
					profile.Label,
					err,
				)
			}

			_, err := fmt.Fprintf(
				stdout,
				"Removed the saved %s API credential.\n",
				profile.Label,
			)

			return err
		})

	case "order":
		order, err := parseAIProviderOrder(args[1:])
		if err != nil {
			return err
		}

		return withApplication(options, func(
			ctx context.Context,
			application *app.Application,
		) error {
			if err := application.SetAIProviderFallbackOrder(
				ctx,
				order,
			); err != nil {
				return fmt.Errorf(
					"save AI provider fallback order: %w",
					err,
				)
			}

			labels := make([]string, 0, len(order))

			for _, provider := range order {
				profile, _ := semantic.LookupProviderProfile(
					semantic.ProviderID(provider),
				)
				labels = append(labels, profile.Label)
			}

			_, err := fmt.Fprintf(
				stdout,
				"Fallback order saved: %s\n",
				strings.Join(labels, " -> "),
			)

			return err
		})

	case "reset-order":
		if len(args) != 1 {
			return errors.New(
				"ai-provider reset-order does not accept additional arguments",
			)
		}

		return withApplication(options, func(
			ctx context.Context,
			application *app.Application,
		) error {
			if err := application.SetAIProviderFallbackOrder(
				ctx,
				nil,
			); err != nil {
				return fmt.Errorf(
					"reset AI provider fallback order: %w",
					err,
				)
			}

			_, err := fmt.Fprintln(
				stdout,
				"Fallback order reset to the built-in default: Groq -> OpenRouter -> DeepSeek -> Hugging Face.",
			)

			return err
		})

	case "preview":
		return executeAIProviderPreview(
			args[1:],
			options,
			stdout,
			stderr,
		)

	default:
		return fmt.Errorf(
			"unknown AI provider command %q; use ai-provider help",
			args[0],
		)
	}
}

func printAIProviderHelp(output io.Writer) {
	fmt.Fprintln(output, "FINISHLINE AI Provider Commands")
	fmt.Fprintln(output, "Usage:")
	fmt.Fprintln(output, "  finishline [global options] ai-provider list")
	fmt.Fprintln(output, "  finishline [global options] ai-provider set-key <provider>")
	fmt.Fprintln(output, "  finishline [global options] ai-provider reveal-key <provider> --confirm-secret-output")
	fmt.Fprintln(output, "  finishline [global options] ai-provider verify <provider>")
	fmt.Fprintln(output, "  finishline [global options] ai-provider remove-key <provider>")
	fmt.Fprintln(output, "  finishline [global options] ai-provider order <provider> [provider ...]")
	fmt.Fprintln(output, "  finishline [global options] ai-provider reset-order")
	fmt.Fprintln(output, "  finishline [global options] ai-provider preview v2 --fixture")
	fmt.Fprintln(output, "Supported providers: groq, openrouter, deepseek, huggingface")
	fmt.Fprintln(output, "set-key reads the key from an interactive console without echoing it.")
	fmt.Fprintln(output, "reveal-key displays an existing decrypted credential locally and requires explicit confirmation.")
	fmt.Fprintln(output, "verify checks an existing encrypted credential using the provider's model-list endpoint.")
	fmt.Fprintln(output, "verify does not generate model responses or consume inference tokens.")
	fmt.Fprintln(output, "API keys are encrypted locally and are never accepted as command-line arguments.")
	fmt.Fprintln(output, "A provider is eligible for fallback only when it has a saved key and appears in the fallback order.")
	fmt.Fprintln(output, "The built-in fallback order is Groq -> OpenRouter -> DeepSeek -> Hugging Face.")
	fmt.Fprintln(output, "preview v2 --fixture runs offline. Live AI evaluation uses objective-draft evaluate with a current free-allocation policy.")
}

func lookupCLIProvider(
	value string,
) (app.AIProviderChoice, semantic.ProviderProfile, error) {
	name := strings.ToLower(strings.TrimSpace(value))

	profile, ok := semantic.LookupProviderProfile(
		semantic.ProviderID(name),
	)

	if !ok {
		return "", semantic.ProviderProfile{}, fmt.Errorf(
			"unsupported provider %q; choose groq, openrouter, deepseek or huggingface",
			value,
		)
	}

	return app.AIProviderChoice(profile.ID), profile, nil
}

func parseAIProviderOrder(
	values []string,
) ([]app.AIProviderChoice, error) {
	if len(values) == 0 {
		return nil, errors.New(
			"provider order requires at least one provider; use reset-order for the built-in default",
		)
	}

	if len(values) > len(app.DefaultAIProviderFallbackOrder) {
		return nil, errors.New(
			"provider order accepts at most four providers",
		)
	}

	order := make(
		[]app.AIProviderChoice,
		0,
		len(values),
	)

	seen := make(
		map[app.AIProviderChoice]struct{},
		len(values),
	)

	for _, value := range values {
		provider, _, err := lookupCLIProvider(value)
		if err != nil {
			return nil, err
		}

		if _, exists := seen[provider]; exists {
			return nil, fmt.Errorf(
				"provider %q appears more than once in the fallback order",
				provider,
			)
		}

		seen[provider] = struct{}{}
		order = append(order, provider)
	}

	return order, nil
}

func printAIProviderStatus(
	ctx context.Context,
	application *app.Application,
	output io.Writer,
) error {
	order, err := application.AIProviderFallbackOrder(ctx)
	if err != nil {
		return fmt.Errorf(
			"load AI provider fallback order: %w",
			err,
		)
	}

	positions := make(
		map[app.AIProviderChoice]int,
		len(order),
	)

	for index, provider := range order {
		positions[provider] = index + 1
	}

	fmt.Fprintln(output, "\nFINISHLINE — AI PROVIDER STATUS")
	fmt.Fprintln(
		output,
		"Provider       Status                  Priority   Default model",
	)

	for _, profile := range semantic.SupportedProviderProfiles() {
		provider := app.AIProviderChoice(profile.ID)

		configured, err := application.HasAIProviderCredential(
			ctx,
			string(provider),
		)
		if err != nil {
			return fmt.Errorf(
				"check %s credential status: %w",
				profile.Label,
				err,
			)
		}

		priority, included := positions[provider]
		priorityText := "excluded"
		status := "not configured"

		if included {
			priorityText = fmt.Sprintf("%d", priority)
		}

		if configured && included {
			status = "enabled"
		} else if configured {
			status = "configured, excluded"
		}

		if _, err := fmt.Fprintf(
			output,
			"%-14s %-23s %-10s %s\n",
			provider,
			status,
			priorityText,
			profile.DefaultModel,
		); err != nil {
			return err
		}
	}

	fmt.Fprintln(output)
	fmt.Fprintln(
		output,
		"Only enabled providers in the priority list can receive evaluation requests.",
	)

	return nil
}
