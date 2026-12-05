package main
import ("log";"dispatch-core/internal/config";"dispatch-core/internal/database";"dispatch-core/internal/http")
func main(){cfg:=config.Load(); db,err:=database.Open(cfg.DatabaseURL); if err!=nil{log.Fatal(err)}; defer db.Close(); router:=http.NewRouter(db); if err:=router.Run(":"+cfg.Port); err!=nil{log.Fatal(err)}}
