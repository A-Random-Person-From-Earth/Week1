package config

import (
    "flag"
    "fmt"
    "os"
    "time"
    "gopkg.in/yaml.v2"
    "strconv"
)

type FileConfig struct {
    Port     string `yaml:"port"`
    Greeting string `yaml:"greeting"`
    Timeout  string `yaml:"timeout"`
    DBHost     string `yaml:"db_host"`
    DBPort     int    `yaml:"db_port"`
    DBUser     string `yaml:"db_user"`
    DBPassword string `yaml:"db_password"`
    DBName     string `yaml:"db_name"`
}

type Config struct{
	Port   string
	Greeting  string
	Timeout time.Duration
        DBHost     string       
        DBPort     int   
        DBUser     string
        DBPassword string    
        DBName     string 
}
func Load() (Config, error) {
    fileConfig := loadConfigFile("config.yaml")
    
    defaultPort := getEnvOrDefault("PORT", fileConfig.Port)
    defaultGreeting := getEnvOrDefault("GREETING", fileConfig.Greeting)
    defaultTimeout := getEnvOrDefault("TIMEOUT", fileConfig.Timeout)
    defaultDBHost := getEnvOrDefault("DB_HOST", fileConfig.DBHost)
    defaultDBPort := getEnvOrDefaultInt("DB_PORT", fileConfig.DBPort)
    defaultDBUser := getEnvOrDefault("DB_USER", fileConfig.DBUser)
    defaultDBPassword := getEnvOrDefault("DB_PASSWORD", fileConfig.DBPassword)
    defaultDBName := getEnvOrDefault("DB_NAME", fileConfig.DBName)
    
    timeoutDuration, err := time.ParseDuration(defaultTimeout)
    if err != nil {
        fmt.Printf("Invalid timeout format: %v, using 30s\n", err)
        timeoutDuration = 30 * time.Second
    }
    
    port := flag.String("port", defaultPort, "Server port")
    greeting := flag.String("greeting", defaultGreeting, "Default greeting for unnamed users")
    timeout := flag.Duration("timeout", timeoutDuration, "Server timeout")
    dbHost := flag.String("db-host", defaultDBHost, "Database host")
    dbPort := flag.Int("db-port", defaultDBPort, "Database port")
    dbUser := flag.String("db-user", defaultDBUser, "Database user")
    dbPassword := flag.String("db-password", defaultDBPassword, "Database password")
    dbName := flag.String("db-name", defaultDBName, "Database name")
    flag.Parse()
    
    return Config{
        Port:     *port,
        Greeting: *greeting,
        Timeout:  *timeout,
        DBHost:     *dbHost,
        DBPort:     *dbPort,
        DBUser:     *dbUser,
        DBPassword: *dbPassword,
        DBName:     *dbName,

    }, nil
}

func loadConfigFile(filename string) FileConfig {
    defaults := FileConfig{
        Port:     ":8080",
        Greeting: "world",
        Timeout:  "30s",
        DBHost:     "localhost",
        DBPort:     5432,
        DBUser:     "postgres", 
        DBPassword: "password",
        DBName:     "myapp",
    }
    data, err := os.ReadFile(filename) 
    if err != nil {
        fmt.Printf("Config file not found (%s), using defaults\n", filename)
        return defaults
    }
    
    var config FileConfig
    err = yaml.Unmarshal(data, &config)
    if err != nil {
        fmt.Printf("Error parsing config file: %v, using defaults\n", err)
        return defaults
    }
    
    fmt.Printf("Loaded config from %s\n", filename)
    return config
}

func getEnvOrDefault(envVar, defaultValue string) string {
    if value := os.Getenv(envVar); value != "" {
         if intVal, err := strconv.Atoi(value); err == nil {
            return intVal
        }
    }
    return defaultValue
}
