package service

import (
	"encoding/json"
	"fmt"
	"sort"

	"ispctl/model"

	"github.com/pkg/errors"
	"github.com/txix-open/isp-kit/rc"
	"github.com/txix-open/isp-kit/rc/schema"
)

// Audit reports the active configs that reference SECRET variables on
// UI-exposed fields. Those values were already rendered into module browsers,
// so the variables must be rotated.
func (c Config) Audit() ([]model.AuditViolation, error) {
	modules, err := c.configRepo.GetAuditModules()
	if err != nil {
		return nil, err
	}

	variables, err := c.configRepo.GetAllVariables()
	if err != nil {
		return nil, err
	}
	secrets := make(map[string]struct{}, len(variables))
	for _, variable := range variables {
		if variable.Type == model.SecretVariableType {
			secrets[variable.Name] = struct{}{}
		}
	}

	violations := make([]model.AuditViolation, 0)
	for _, module := range modules {
		configuration, err := c.configRepo.GetConfigByModuleName(module.Name)
		if err != nil {
			if errors.Is(err, model.ErrModuleNotFound) {
				continue // no active config — nothing to audit
			}
			return nil, err
		}
		moduleViolations, err := auditModule(module.Name, module.ConfigSchema, configuration.Data, secrets)
		if err != nil {
			return nil, errors.WithMessagef(err, "module [%s]", module.Name)
		}
		violations = append(violations, moduleViolations...)
	}

	sort.Slice(violations, func(i, j int) bool {
		if violations[i].Module != violations[j].Module {
			return violations[i].Module < violations[j].Module
		}
		return violations[i].Path < violations[j].Path
	})
	return violations, nil
}

// auditModule returns the violations of a single module: UI-exposed paths whose
// config references SECRET variables, and sensitive paths whose config value
// is not a single reference to a SECRET variable. The schema and the config
// are read with the shared isp-kit readers, in the same currency as the
// config-service secret policy. Unlike the write policy, the audit reports
// composite JSON strings: refs inside a composite on a UI path were rendered
// into module browsers, and a composite value in a sensitive field is
// reported as a plain value (report-only in stage 1). Any array element with
// a violating value reports the path.
func auditModule(moduleName string, schemaData json.RawMessage, configData map[string]any, secrets map[string]struct{}) ([]model.AuditViolation, error) {
	var uiPaths, sensitivePaths []string
	if len(schemaData) > 0 {
		var err error
		uiPaths, err = schema.UIExposedPaths(schemaData)
		if err != nil {
			return nil, err
		}
		sensitivePaths, err = schema.SensitivePaths(schemaData)
		if err != nil {
			return nil, err
		}
	}

	configBytes, err := json.Marshal(configData)
	if err != nil {
		return nil, errors.WithMessage(err, "marshal config data")
	}
	leaves, err := rc.PlaceHolderReader(configBytes)
	if err != nil {
		return nil, err
	}

	violations := make([]model.AuditViolation, 0)
	for _, path := range uiPaths {
		seen := make(map[string]struct{})
		secretNames := make([]string, 0)
		for _, leaf := range leaves[path] {
			for _, name := range leaf.Refs {
				if _, isSecret := secrets[name]; !isSecret {
					continue
				}
				if _, dup := seen[name]; dup {
					continue
				}
				seen[name] = struct{}{}
				secretNames = append(secretNames, name)
			}
		}
		if len(secretNames) == 0 {
			continue
		}
		sort.Strings(secretNames)
		violations = append(violations, model.AuditViolation{
			Module:    moduleName,
			Path:      path,
			Variables: secretNames,
			Reason:    "secret variable in ui-exposed field",
		})
	}

	for _, path := range sensitivePaths {
		for _, leaf := range leaves[path] {
			if leaf.Value == "" {
				continue // absent or empty element
			}
			if name, isRef := rc.SingleVariableRef(leaf.Value); isRef {
				if _, isSecret := secrets[name]; isSecret {
					continue // a reference to a SECRET variable is compliant
				}
				violations = append(violations, model.AuditViolation{
					Module:    moduleName,
					Path:      path,
					Variables: []string{name},
					Reason:    fmt.Sprintf("references non-SECRET variable %s", name),
				})
				break
			}
			// A plain value, including composite JSON strings, is reported.
			violations = append(violations, model.AuditViolation{
				Module:    moduleName,
				Path:      path,
				Variables: []string{},
				Reason:    "plain value in sensitive field",
			})
			break
		}
	}
	return violations, nil
}
