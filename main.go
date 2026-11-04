package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
)

func main() {
	router := gin.Default()
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	var db *sql.DB
	if dsn := os.Getenv("TASKHUB_MYSQL_DSN"); dsn != "" {
		config, err := mysql.ParseDSN(dsn)
		if err != nil {
			log.Fatal("invalid TASKHUB_MYSQL_DSN")
		}
		connector, err := mysql.NewConnector(config)
		if err != nil {
			log.Fatal("could not configure MySQL connection")
		}
		db = sql.OpenDB(connector)
		defer db.Close()
	}

	router.GET("/readyz", func(c *gin.Context) {
		if db == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "mysql_unconfigured"})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "mysql_unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	addr := os.Getenv("TASKHUB_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
