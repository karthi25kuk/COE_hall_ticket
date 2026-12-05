
package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var DB *sql.DB

func ConnectDatabase() {

	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	// Read database configuration
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	// Create MySQL connection string
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		dbUser,
		dbPassword,
		dbHost,
		dbPort,
		dbName,
	)

	// Open database connection
	var errDB error
	DB, errDB = sql.Open("mysql", dsn)
	if errDB != nil {
		log.Fatal("Database configuration error:", errDB)
	}

	// Check database connection
	errDB = DB.Ping()
	if errDB != nil {
		log.Fatal("MySQL connection failed:", errDB)
	}

	log.Println("MySQL database connected successfully!")
}


//& "C:\Program Files\MySQL\MySQL Server 8.0\bin\mysql.exe" -u root -p