package repository
import ("context";"dispatch-core/internal/model";"github.com/jackc/pgx/v5/pgxpool")
type Jobs struct{DB *pgxpool.Pool}
func(r Jobs)List(ctx context.Context)([]model.Job,error){rows,err:=r.DB.Query(ctx,`SELECT id,reference,destination,status,created_at FROM delivery_jobs ORDER BY created_at DESC`);if err!=nil{return nil,err};defer rows.Close();result:=make([]model.Job,0);for rows.Next(){var j model.Job;if err:=rows.Scan(&j.ID,&j.Reference,&j.Destination,&j.Status,&j.CreatedAt);err!=nil{return nil,err};result=append(result,j)};return result,rows.Err()}
