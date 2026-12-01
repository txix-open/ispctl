package tests_test

import (
	"errors"
	"testing"

	"ispctl/model"
	"ispctl/service"
)

// fakeConfigRepo implements the service.configRepo contract; only
// GetAuditReport is backed by real values — Audit delegates the report to
// the config-service endpoint.
type fakeConfigRepo struct {
	violations    []model.AuditViolation
	err           error
	lastRequested string
}

func (r *fakeConfigRepo) GetAvailableConfigs() ([]model.ModuleInfo, error) {
	return nil, errors.New("not used in tests")
}

func (r *fakeConfigRepo) GetAuditReport(moduleName string) ([]model.AuditViolation, error) {
	r.lastRequested = moduleName
	if r.err != nil {
		return nil, r.err
	}
	return r.violations, nil
}

func (r *fakeConfigRepo) GetConfigByModuleName(name string) (*model.Config, error) {
	return nil, errors.New("not used in tests")
}

func (r *fakeConfigRepo) CreateUpdateConfig(request model.Config) (*model.Config, error) {
	return nil, errors.New("not used in tests")
}

func (r *fakeConfigRepo) GetSchemaByModuleId(moduleId string) (*model.ConfigSchema, error) {
	return nil, errors.New("not used in tests")
}

func (r *fakeConfigRepo) GetAllVariables() ([]model.Variable, error) {
	return nil, errors.New("not used in tests")
}

func (r *fakeConfigRepo) GetVariableByName(variableName string) (*model.Variable, error) {
	return nil, errors.New("not used in tests")
}

func (r *fakeConfigRepo) UpsertVariables(request []model.UpsertVariableRequest) error {
	return errors.New("not used in tests")
}

func (r *fakeConfigRepo) DeleteVariable(variableName string) error {
	return errors.New("not used in tests")
}

func TestAuditPassthrough(t *testing.T) {
	t.Parallel()
	repo := &fakeConfigRepo{violations: []model.AuditViolation{
		{Module: "m1", Path: "secrets", Variables: []string{"s1"}, Reason: "secret variable in ui-exposed field"},
		{Module: "m2", Path: "token", Variables: []string{}, Reason: "plain value in sensitive field"},
	}}
	config := service.NewConfig(false, repo)

	violations, err := config.Audit("")
	if err != nil {
		t.Fatalf("Audit: %v", err)
	}
	if len(violations) != 2 {
		t.Fatalf("violations = %v, want the 2 report rows as returned", violations)
	}
	if repo.lastRequested != "" {
		t.Fatalf("moduleName = %q, want empty: an empty filter reports every module", repo.lastRequested)
	}
}

func TestAuditModuleNameFilter(t *testing.T) {
	t.Parallel()
	repo := &fakeConfigRepo{}
	config := service.NewConfig(false, repo)

	if _, err := config.Audit("m1"); err != nil {
		t.Fatalf("Audit: %v", err)
	}
	if repo.lastRequested != "m1" {
		t.Fatalf("moduleName = %q, want m1: the filter is passed to the config-service", repo.lastRequested)
	}
}

func TestAuditError(t *testing.T) {
	t.Parallel()
	repo := &fakeConfigRepo{err: errors.New("endpoint unavailable")}
	config := service.NewConfig(false, repo)

	if _, err := config.Audit(""); err == nil {
		t.Fatal("Audit: expected an error, got nil")
	}
}
