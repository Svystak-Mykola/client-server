package main

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"log"
	"net"
	"net/http"
	_ "practice5/docs"
	"practice5/internal/api"
	"practice5/internal/config"
	"practice5/internal/database"
	"time"
)

// @title Incident Tracker API
// @version 1.0
// @description REST service for technical incidents.
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter Bearer followed by a space and your JWT.
func main() {
	c, e := config.Load()
	if e != nil {
		log.Fatal(e)
	}
	r := gin.Default()
	db, e := database.Open(c)
	if e != nil {
		log.Fatal(e)
	}
	sql, _ := db.DB()
	defer sql.Close()
	a := api.API{DB: db, Secret: c.Secret}
	a.Routes(r)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	addr := net.JoinHostPort(c.Host, c.Port)
	log.Printf("[СЕРВЕР] Сервіс успішно запущено на http://%s", addr)
	log.Printf("[СЕРВЕР] Swagger UI доступний за адресою: http://%s/swagger/index.html", addr)
	srv := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second}
	if e = srv.ListenAndServe(); e != nil && e != http.ErrServerClosed {
		log.Print(e)
	}
}
