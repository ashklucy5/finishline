package app

import (
	"context"
	"errors"
	"testing"

	graphreadmodel "github.com/ashklucy5/finishline/backend/internal/intelligence/graph/readmodel"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type graphReadModelRepositoryStub struct{}

func (graphReadModelRepositoryStub) GraphRevision(
	ctx context.Context,
	projectID id.UUID,
) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	return 1, nil
}

func (graphReadModelRepositoryStub) LoadProjectGraph(
	ctx context.Context,
	projectID id.UUID,
	expectedRevision int64,
) (*graphreadmodel.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return nil, errors.New(
		"not used by application accessor test",
	)
}

func TestGraphReadModelCanBeInstalledOnce(t *testing.T) {
	application, _, _ := newTestApplication(t)
	defer application.Close()

	if application.GraphReadModel() != nil {
		t.Fatal("GraphReadModel should be nil before installation")
	}

	service, err := graphreadmodel.NewService(
		graphReadModelRepositoryStub{},
		nil,
		nil,
	)
	if err != nil {
		t.Fatalf("construct graph read model service: %v", err)
	}

	if err := application.SetGraphReadModel(service); err != nil {
		t.Fatalf("install graph read model service: %v", err)
	}

	if application.GraphReadModel() != service {
		t.Fatal("GraphReadModel returned a different service")
	}

	if err := application.SetGraphReadModel(service); err == nil {
		t.Fatal("second graph read model installation should fail")
	}
}

func TestSetGraphReadModelRejectsNil(t *testing.T) {
	application, _, _ := newTestApplication(t)
	defer application.Close()

	if err := application.SetGraphReadModel(nil); err == nil {
		t.Fatal("nil graph read model service should be rejected")
	}
}

func TestNilApplicationGraphReadModelIsSafe(t *testing.T) {
	var application *Application

	if application.GraphReadModel() != nil {
		t.Fatal("nil Application should return nil GraphReadModel")
	}

	if err := application.SetGraphReadModel(nil); err == nil {
		t.Fatal("nil Application should reject installation")
	}
}
