package policy

func EvaluateOptimisticVersionMatches(ctx Context) (Result, error) {
	contract := newDecisionContract(ctx, "version_conflict")
	contract.RequireTenant()
	contract.RejectWhen(ctx.Version != ctx.ExpectedVersion, "version_conflict precondition failed")
	return contract.Result()
}
