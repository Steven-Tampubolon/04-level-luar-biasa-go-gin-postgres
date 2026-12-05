package database
import ("context";"time";"github.com/jackc/pgx/v5/pgxpool")
func Open(url string)(*pgxpool.Pool,error){ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second); defer cancel(); pool,err:=pgxpool.New(ctx,url); if err!=nil{return nil,err}; if err:=pool.Ping(ctx); err!=nil{pool.Close();return nil,err};return pool,nil}
