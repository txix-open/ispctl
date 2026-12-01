package model

type AuditRequest struct {
	ModuleName string
}

type AuditViolation struct {
	Module    string
	Path      string
	Variables []string
	Reason    string
}
