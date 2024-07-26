package In_memory_database

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

type Row map[string]interface{}

type Table struct {
	mu   sync.RWMutex
	rows []Row
}

type Database struct {
	mu    sync.RWMutex
	table map[string]*Table
}

func NewDatabase() *Database {
	return &Database{
		table: make(map[string]*Table),
	}
}

func (db *Database) CreateTable(tablename string) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.table[tablename] = &Table{rows: []Row{}}
}

func (db *Database) InsertRow(tableName string, row Row) {
	db.mu.RLock()
	table, exists := db.table[tableName]
	db.mu.RUnlock()

	if !exists {
		fmt.Printf("Table %s does not exist\n", tableName)
		return
	}

	table.mu.Lock()
	defer table.mu.Unlock()
	table.rows = append(table.rows, row)
}

func (db *Database) SelectAll(tableName string) []Row {
	db.mu.RLock()
	table, exists := db.table[tableName]
	db.mu.RUnlock()

	if !exists {
		fmt.Printf("Table %s does not exist\n", tableName)
		return nil
	}

	table.mu.RLock()
	defer table.mu.RUnlock()
	return table.rows
}

func (db *Database) DeleteRow(tableName string, rowID int64) {
	db.mu.RLock()
	table, exists := db.table[tableName]
	db.mu.RUnlock()

	if !exists {
		fmt.Printf("Table %s does not exist\n", tableName)
		return
	}

	table.mu.Lock()
	defer table.mu.Unlock()

	// Find the index of the row to delete
	for i, row := range table.rows {
		if row["id"].(int64) == rowID {
			// Remove the row by swapping with the last one and slicing off
			table.rows[i] = table.rows[len(table.rows)-1]
			table.rows = table.rows[:len(table.rows)-1]
			return
		}
	}
}

type QueryProcessor struct {
	db *Database
}

func NewQueryProcessor(db *Database) *QueryProcessor {
	return &QueryProcessor{db: db}
}

func (qp *QueryProcessor) ExecuteQuery(query string) (interface{}, error) {
	parts := strings.Fields(query)
	if len(parts) < 1 {
		return nil, fmt.Errorf("invalid query")
	}

	switch parts[0] {
	case "CREATE":
		return qp.executeCreate(parts)
	case "INSERT":
		return qp.executeInsert(parts)
	case "SELECT":
		return qp.executeSelect(parts)
	case "DELETE":
		return qp.executeDelete(parts)
	default:
		return nil, fmt.Errorf("unsupported query")
	}
}

func (qp *QueryProcessor) executeCreate(parts []string) (interface{}, error) {
	if len(parts) < 3 || parts[1] != "TABLE" {
		return nil, fmt.Errorf("invalid CREATE query")
	}
	tableName := parts[2]

	qp.db.CreateTable(tableName)
	return fmt.Sprintf("Table %s created", tableName), nil
}

func (qp *QueryProcessor) executeInsert(parts []string) (interface{}, error) {
	if len(parts) < 5 || parts[1] != "INTO" {
		return nil, fmt.Errorf("invalid INSERT query")
	}
	tableName := parts[2]
	columns := strings.Split(parts[3], ",")
	values := strings.Split(parts[4], ",")

	if len(columns) != len(values) {
		return nil, fmt.Errorf("mismatch between columns and values")
	}

	row := make(Row)
	for i := range columns {
		row[columns[i]] = values[i]
	}

	// Auto-increment ID for simplicity
	row["id"] = int64(len(row))

	qp.db.InsertRow(tableName, row)
	return fmt.Sprintf("1 row inserted into %s", tableName), nil
}

func (qp *QueryProcessor) executeSelect(parts []string) (interface{}, error) {
	if len(parts) < 4 || parts[1] != "*" || parts[2] != "FROM" {
		return nil, fmt.Errorf("invalid SELECT query")
	}
	tableName := parts[3]

	rows := qp.db.SelectAll(tableName)
	return rows, nil
}

func (qp *QueryProcessor) executeDelete(parts []string) (interface{}, error) {
	if len(parts) < 5 || parts[1] != "FROM" || parts[3] != "WHERE" {
		return nil, fmt.Errorf("invalid DELETE query")
	}
	tableName := parts[2]
	condition := strings.Split(parts[4], "=")
	if len(condition) != 2 || condition[0] != "id" {
		return nil, fmt.Errorf("unsupported DELETE condition")
	}

	rowID, err := strconv.ParseInt(condition[1], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid row ID")
	}

	qp.db.DeleteRow(tableName, rowID)
	return fmt.Sprintf("Row with id %d deleted from %s", rowID, tableName), nil
}

func main() {
	db := NewDatabase()
	qp := NewQueryProcessor(db)

	// Example usage
	_, err := qp.ExecuteQuery("CREATE TABLE users")
	if err != nil {
		fmt.Println("Error:", err)
	}

	_, err = qp.ExecuteQuery("INSERT INTO users name,email John,john@example.com")
	if err != nil {
		fmt.Println("Error:", err)
	}

	result, err := qp.ExecuteQuery("SELECT * FROM users")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	_, err = qp.ExecuteQuery("DELETE FROM users WHERE id=1")
	if err != nil {
		fmt.Println("Error:", err)
	}

	result, err = qp.ExecuteQuery("SELECT * FROM users")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}
}
