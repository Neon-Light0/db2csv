package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

type Config struct {
	DriveName string `json:"driveName"`
	User      string `json:"user"`
	Password  string `json:"password"`
	Host      string `json:"host"`
	DBName    string `json:"dbname"`
	Port      int    `json:"port"`
    OutDir    string `json:"outDir"`    
	Queries   []Queries `json:"queries"`
}

type Queries struct {
    Name string `json:"name"`
	Path string `json:"path"`
}

func connectDatabase(config *Config) (*sql.DB, error){
	user := config.User;
	password := config.Password;
	host := config.Host;
	dbname := config.DBName;
	port := config.Port;
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", user, password, host, port, dbname);
	db, err := sql.Open(config.DriveName, dsn);
	return db, err;
}

func outputQueryResToCSV(queryName string, rows *sql.Rows, outDir string) error {
    err := os.MkdirAll(outDir, 0755)
    
    if (err != nil)  {
        return err;
    }
    
    outputPath := filepath.Join(outDir, queryName + ".csv");
    outputFile, err := os.Create(outputPath);

     // Get column names
    columns, err := rows.Columns()
    if err != nil {
        panic(err)
    }

    for i := 0; i < len(columns); i++ {
        if i == len(columns) - 1 {
            _, err = outputFile.WriteString(columns[i] + "\n");
        } else {
            _, err = outputFile.WriteString(columns[i] + ";");
        }

        if (err != nil) {
            return err;
        }
    }

    // Iterate through rows
    for rows.Next() {
        rawValues := make([]interface{}, len(columns))
        scanArgs := make([]interface{}, len(columns))
        for i := range rawValues {
            scanArgs[i] = &rawValues[i]
        }

        if err := rows.Scan(scanArgs...); err != nil {
            return err;
        }

        // Convert all columns to string
        record := make([]string, len(columns))

        for i, v := range rawValues {
            if v == nil {
                record[i] = "NULL"
            } else if b, ok := v.([]byte); ok {
                record[i] = string(b) // convert []byte to string
            } else {
                record[i] = fmt.Sprintf("%v", v)
            }

            if len(record[i]) == 0 {
                record[i] = "NULL";
            }

            if i == len(columns) - 1 {
                _, err = outputFile.WriteString(record[i] + "\n");
            } else {
                _, err = outputFile.WriteString(record[i] + ";");
            }

            if (err != nil) {
                return err;
            }
        }
    }

    if err := rows.Err(); err != nil {
        return err;
    }

    return nil;
}

func runQueries(queries []Queries, db *sql.DB, outDir string) (error) {
    size := len(queries);

    for i := 0; i < size; i++ {
        fmt.Printf("Running query \"%s\" (%d/%d)...\n", queries[i].Name, i + 1, size);
        queryFile, err := os.ReadFile(queries[i].Path);

        if (err != nil) {
            return err;
        }

        query := string(queryFile);
        rows, err := db.Query(query)
       
        if (err != nil) {
            return err;
        }
        
        defer rows.Close()

        err = outputQueryResToCSV(queries[i].Name, rows, outDir);

        if (err != nil){
            return err;
        }
    }

    return nil;
}

func main() {
    fmt.Println("Starting script...");
    CONFIG_PATH := "config.json";
    fmt.Printf("Reading configuration from %s...\n", CONFIG_PATH);
    data, err := os.ReadFile(CONFIG_PATH);

    if (err != nil) {
        panic(err);
    }

    fmt.Println("Parsing json...");
    var config Config;
    err = json.Unmarshal(data, &config);

    if (err != nil) {
        panic(err);
    }

    fmt.Println("Connecting to databse...");
	db, err := connectDatabase(&config);
    
	if err != nil {
		panic(err);
	}

	defer db.Close()

    db.SetConnMaxLifetime(time.Minute * 10)
    db.SetMaxOpenConns(10)
    db.SetMaxIdleConns(10)
    
    fmt.Printf("Successfully connected to %s, running queries...\n", config.DBName);
    err = runQueries(config.Queries, db, config.OutDir);

    if (err != nil) {
        panic(err);
    }

    fmt.Printf("Queries successfully performed. Check the directory: \"%s\" for results.\n", config.OutDir);
}