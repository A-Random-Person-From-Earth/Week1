package server

import (
    "fmt"
    "net/http"
    "strconv" 
    "github.com/A-Random-Person-From-Earth/go-camp/internal/greet"
    "github.com/gin-gonic/gin"
    "github.com/A-Random-Person-From-Earth/go-camp/internal/config"
    "github.com/A-Random-Person-From-Earth/go-camp/internal/db"
)

func Start(cfg config.Config) error {
    r := gin.Default()
    
    r.GET("/", func(c *gin.Context) {
        name := c.Query("name")
        if name == "" {
            name = cfg.Greeting
        }
        
        message := greet.Greet(name)
        c.String(http.StatusOK, message)
    })
    
    r.POST("/users", func(c *gin.Context) {
        var user db.User
        
        if err := c.BindJSON(&user); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        
        query := `INSERT INTO users (name, email) VALUES ($1, $2)`
        _, err := db.Pool.Exec(c.Request.Context(), query, user.Name, user.Email)
        
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
            return
        }
        
        c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
    })

    r.GET("/users/:id", func(c *gin.Context) {
        idStr := c.Param("id")
        
        id, err := strconv.Atoi(idStr)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
            return
        }
        
        var user db.User
        
        query := `SELECT id, name, email, created_at FROM users WHERE id = $1`
        err = db.Pool.QueryRow(c.Request.Context(), query, id).
            Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
        
        if err != nil {
            c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
            return
        }
        
        c.JSON(http.StatusOK, user)
    })

   r.GET("/healthz", func(c *gin.Context) {
    if err := db.Health(); err != nil {
        c.JSON(http.StatusServiceUnavailable, gin.H{
            "status": "unhealthy",
            "database": err.Error(),
        })
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "status": "healthy",
        "database": "ok",
    })
}) 
    fmt.Printf("Starting server on %s\n", cfg.Port)
    
    return r.Run(cfg.Port)
}
