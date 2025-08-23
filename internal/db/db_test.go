package db

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"
    "strconv"
    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/A-Random-Person-From-Earth/go-camp/internal/config"
    "github.com/A-Random-Person-From-Earth/go-camp/internal/server"
)

var testDB *pgxpool.Pool

func TestMain(m *testing.M) {
    if err := setupTestDB(); err != nil {
        fmt.Printf("Failed to setup test database: %v\n", err)
        os.Exit(1)
    }
    
    code := m.Run()
    
    teardownTestDB()
    os.Exit(code)
}

func setupTestDB() error {
    connStr := "host=localhost port=5432 user=postgres password=password dbname=myapp_test sslmode=disable"
    
    var err error
    testDB, err = pgxpool.New(context.Background(), connStr)
    if err != nil {
        return fmt.Errorf("failed to connect to test database: %w", err)
    }
    
    createTableSQL := `
    CREATE TABLE IF NOT EXISTS users (
        id         SERIAL PRIMARY KEY,
        name       VARCHAR(255) NOT NULL,
        email      VARCHAR(255) UNIQUE NOT NULL,
        created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
    );`
    
    _, err = testDB.Exec(context.Background(), createTableSQL)
    if err != nil {
        return fmt.Errorf("failed to create test table: %w", err)
    }
    
    Pool = testDB
    
    return nil
}

func teardownTestDB() {
    if testDB != nil {
        testDB.Close()
    }
}

func cleanupUsers() {
    testDB.Exec(context.Background(), "DELETE FROM users")
}

func TestUserInsertAndSelect(t *testing.T) {
    cleanupUsers()
    
    gin.SetMode(gin.TestMode)
    
    cfg := config.Config{
        Port:     ":8080",
        Greeting: "test",
        Timeout:  30 * time.Second,
    }
    
    router := setupTestRouter(cfg)
    
    testUser := User{
        Name:  "Test User",
        Email: "test@example.com",
    }
    
    t.Run("POST /users - create user", func(t *testing.T) {
        userJSON, err := json.Marshal(testUser)
        if err != nil {
            t.Fatalf("Failed to marshal user: %v", err)
        }
        
        req, err := http.NewRequest("POST", "/users", bytes.NewBuffer(userJSON))
        if err != nil {
            t.Fatalf("Failed to create request: %v", err)
        }
        req.Header.Set("Content-Type", "application/json")
        
        w := httptest.NewRecorder()
        
        router.ServeHTTP(w, req)
        
        if w.Code != http.StatusCreated {
            t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
        }
        
        var count int
        err = testDB.QueryRow(context.Background(), 
            "SELECT COUNT(*) FROM users WHERE email = $1", testUser.Email).Scan(&count)
        if err != nil {
            t.Fatalf("Failed to query database: %v", err)
        }
        
        if count != 1 {
            t.Errorf("Expected 1 user in database, found %d", count)
        }
    })
    
    t.Run("GET /users/:id - get user by ID", func(t *testing.T) {
        var userID int
        var createdAt time.Time
        err := testDB.QueryRow(context.Background(),
            "SELECT id, created_at FROM users WHERE email = $1", testUser.Email).
            Scan(&userID, &createdAt)
        if err != nil {
            t.Fatalf("Failed to get user ID: %v", err)
        }
        
        req, err := http.NewRequest("GET", fmt.Sprintf("/users/%d", userID), nil)
        if err != nil {
            t.Fatalf("Failed to create request: %v", err)
        }
        
        w := httptest.NewRecorder()
        
        router.ServeHTTP(w, req)
        
        if w.Code != http.StatusOK {
            t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
        }
        
        var responseUser User
        err = json.Unmarshal(w.Body.Bytes(), &responseUser)
        if err != nil {
            t.Fatalf("Failed to parse response: %v", err)
        }
        
        if responseUser.ID != int64(userID) {
            t.Errorf("Expected ID %d, got %d", userID, responseUser.ID)
        }
        if responseUser.Name != testUser.Name {
            t.Errorf("Expected name %s, got %s", testUser.Name, responseUser.Name)
        }
        if responseUser.Email != testUser.Email {
            t.Errorf("Expected email %s, got %s", testUser.Email, responseUser.Email)
        }
        if responseUser.CreatedAt.IsZero() {
            t.Error("CreatedAt should not be zero")
        }
    })
    
    t.Run("Full integration - POST then GET", func(t *testing.T) {
        cleanupUsers() 
        
        newUser := User{
            Name:  "Integration Test User",
            Email: "integration@example.com",
        }
        
        userJSON, _ := json.Marshal(newUser)
        req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(userJSON))
        req.Header.Set("Content-Type", "application/json")
        w := httptest.NewRecorder()
        router.ServeHTTP(w, req)
        
        if w.Code != http.StatusCreated {
            t.Fatalf("Failed to create user: status %d", w.Code)
        }
        
        var userID int
        err := testDB.QueryRow(context.Background(),
            "SELECT id FROM users WHERE email = $1", newUser.Email).Scan(&userID)
        if err != nil {
            t.Fatalf("Failed to get created user ID: %v", err)
        }
        
        req, _ = http.NewRequest("GET", fmt.Sprintf("/users/%d", userID), nil)
        w = httptest.NewRecorder()
        router.ServeHTTP(w, req)
        
        if w.Code != http.StatusOK {
            t.Fatalf("Failed to get user: status %d", w.Code)
        }
        
        var retrievedUser User
        json.Unmarshal(w.Body.Bytes(), &retrievedUser)
        
        if retrievedUser.Name != newUser.Name || retrievedUser.Email != newUser.Email {
            t.Error("Round-trip failed: retrieved user doesn't match created user")
        }
    })
}

func setupTestRouter(cfg config.Config) *gin.Engine {
    r := gin.New()
    
    r.POST("/users", func(c *gin.Context) {
        var user User
        
        if err := c.BindJSON(&user); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        
        query := `INSERT INTO users (name, email) VALUES ($1, $2)`
        _, err := Pool.Exec(c.Request.Context(), query, user.Name, user.Email)
        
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
        
        var user User
        
        query := `SELECT id, name, email, created_at FROM users WHERE id = $1`
        err = Pool.QueryRow(c.Request.Context(), query, id).
            Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
        
        if err != nil {
            c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
            return
        }
        
        c.JSON(http.StatusOK, user)
    })
    
    return r
}
