package http
import ("net/http";"dispatch-core/internal/repository";"dispatch-core/internal/service";"github.com/gin-gonic/gin";"github.com/jackc/pgx/v5/pgxpool")
func NewRouter(db *pgxpool.Pool)*gin.Engine{r:=gin.Default();jobs:=service.JobService{Repo:repository.Jobs{DB:db}};r.GET("/api/jobs",func(c *gin.Context){items,err:=jobs.List(c.Request.Context());if err!=nil{c.JSON(http.StatusInternalServerError,gin.H{"error":"could not load jobs"});return};c.JSON(http.StatusOK,gin.H{"items":items})});r.GET("/health",func(c *gin.Context){c.JSON(http.StatusOK,gin.H{"status":"ok"})});return r}
