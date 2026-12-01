package model

// AuditRequest is the filter of the secret policy audit report. An empty
// ModuleName reports every module.
type AuditRequest struct {
	ModuleName string
}

// AuditViolation names a config field that violates the secret policy in the
// module's active config: a UI-exposed field referencing a SECRET variable,
// or a sensitive field holding a plain value or a non-SECRET reference.
type AuditViolation struct {
	Module    string
	Path      string
	Variables []string
	Reason    string
}
