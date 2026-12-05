package service
import ("context";"dispatch-core/internal/model";"dispatch-core/internal/repository")
type JobService struct{Repo repository.Jobs}
func(s JobService)List(ctx context.Context)([]model.Job,error){return s.Repo.List(ctx)}
