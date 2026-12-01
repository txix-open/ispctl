package service

import "ispctl/model"

func (c Config) Audit(moduleName string) ([]model.AuditViolation, error) {
	return c.configRepo.GetAuditReport(moduleName)
}
