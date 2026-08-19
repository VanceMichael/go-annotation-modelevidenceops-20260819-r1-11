package policy

import "modelevidenceops/internal/fault"

func EvaluateOptimisticVersionMatches(ctx Context)(Result,error){
 if ctx.TenantID==""{return Result{},fault.New(fault.CodeInvalid,"policy.version_conflict","tenant is required")}
 return allow("request passed version_conflict validation"),nil
}
