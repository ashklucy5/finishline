package semantic

import (
	"context"
	"encoding/hex"
	"errors"
)

var (
	ErrInvalidEvaluationProviderV2 = errors.New(
		"invalid semantic evaluation v2 provider",
	)
)

type EvaluationProviderV2 interface {
	Evaluate(
		context.Context,
		EvaluationRequestV2,
	) (EvaluationResponseV2, error)
}

type JSONEvaluationProviderV2 struct {
	generator JSONGenerator
}

var _ EvaluationProviderV2 = (*JSONEvaluationProviderV2)(nil)

func NewJSONEvaluationProviderV2(
	generator JSONGenerator,
) (*JSONEvaluationProviderV2, error) {
	if generator == nil {
		return nil, ErrInvalidEvaluationProviderV2
	}

	return &JSONEvaluationProviderV2{
		generator: generator,
	}, nil
}

func (p *JSONEvaluationProviderV2) Evaluate(
	ctx context.Context,
	request EvaluationRequestV2,
) (EvaluationResponseV2, error) {
	if p == nil || p.generator == nil || ctx == nil {
		return EvaluationResponseV2{}, ErrInvalidEvaluationProviderV2
	}

	if err := ctx.Err(); err != nil {
		return EvaluationResponseV2{}, err
	}

	if _, err := request.Document(); err != nil {
		return EvaluationResponseV2{}, err
	}

	digest := request.Digest()

	invocation := JSONInvocation{
		Instructions:   evaluationV2Instructions,
		RequestJSON:    request.JSON(),
		RequestDigest:  hex.EncodeToString(digest[:]),
		MaxOutputBytes: MaxResponseBytes,
		ResponseSchema: JSONResponseSchemaEvaluationV2,
	}

	raw, err := p.generator.Generate(ctx, invocation)

	if ctxErr := ctx.Err(); ctxErr != nil {
		return EvaluationResponseV2{}, ctxErr
	}

	if err != nil {
		return EvaluationResponseV2{}, err
	}

	if len(raw) == 0 || len(raw) > MaxResponseBytes {
		return EvaluationResponseV2{}, ErrInvalidEvaluationV2
	}

	return DecodeEvaluationV2(request, raw)
}
