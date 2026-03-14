package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

const default_config_path = "config.json";
var config Config;

type Config struct {
	DriveName string `json:"driveName"`
	User      string `json:"user"`
	Password  string `json:"password"`
	Host      string `json:"host"`
	DBName    string `json:"dbname"`
	Port      int    `json:"port"`
    OutDir    string `json:"outDir"`
    Delimiter string `json:"delimiter"`    
	Queries   []Queries `json:"queries"`
}

type Queries struct {
    Name string `json:"name"`
	Path string `json:"path"`
}

func connectDatabase() (*sql.DB, error){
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
            switch val := v.(type) {
            case nil:
                record[i] = "NULL"
            case []byte:
                record[i] = string(val)
            default:
                record[i] = fmt.Sprint(val)
            }
        }

        line := strings.Join(record, config.Delimiter) + "\n"
        _, err = outputFile.WriteString(line)

        if err != nil {
            return err
        }
    }

    if err := rows.Err(); err != nil {
        return err;
    }

    return nil;
}

func runQueries(db *sql.DB) (error) {
    size := len(config.Queries);

    for i := 0; i < size; i++ {
        fmt.Printf("Running query \"%s\" (%d/%d)...\n", config.Queries[i].Name, i + 1, size);
        queryFile, err := os.ReadFile(config.Queries[i].Path);

        if (err != nil) {
            return err;
        }

        query := string(queryFile);
        rows, err := db.Query(query)
       
        if (err != nil) {
            return err;
        }
        
        defer rows.Close()

        err = outputQueryResToCSV(config.Queries[i].Name, rows, config.OutDir);

        if (err != nil){
            return err;
        }
    }

    return nil;
}

func main() {
    config_path := flag.String("config", default_config_path, "Path to the configuration file");
    flag.Parse();

    fmt.Println("Starting script...");
    fmt.Printf("Reading configuration from %s...\n", default_config_path);

    data, err := os.ReadFile(*config_path);

    if (err != nil) {
        panic(err);
    }

    err = json.Unmarshal(data, &config);

    if (err != nil) {
        panic(err);
    }

    fmt.Println("Connecting to databse...");
	db, err := connectDatabase();
    
	if err != nil {
		panic(err);
	}

	defer db.Close()

    fmt.Printf("Successfully connected to %s, running queries...\n", config.DBName);
    err = runQueries(db);

    if (err != nil) {
        panic(err);
    }

    fmt.Printf("Queries performed successfully. Check the directory: \"%s\" for query results.\n", config.OutDir);
}