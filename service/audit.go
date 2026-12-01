package service

import "ispctl/model"

// Audit returns the secret policy report of the active configs as computed by
// the config-service (endpoint config/config/audit): SECRET references in
// ui-exposed fields and plain or non-SECRET values in sensitive fields. An
// empty moduleName reports every module.
func (c Config) Audit(moduleName string) ([]model.AuditViolation, error) {
	return c.configRepo.GetAuditReport(moduleName)
}
