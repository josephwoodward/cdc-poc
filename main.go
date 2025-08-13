package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
)

type changeTable struct {
	captureInstance string
	startLsn        []byte
	endLsn          []byte
}

func main() {
	db, err := sql.Open("sqlserver", "sqlserver://sa:YourStrong!Passw0rd@localhost:1433?database=mydb&encrypt=disable")
	if err != nil {
		log.Fatal("Failed to connect to SQL Server:", err)
	}
	defer db.Close()

	var (
		fromLSN []byte
		toLSN   []byte
	)

	// check if CDC is enabled:
	ct, err := cdcEnabled(db)
	if err != nil {
		log.Printf("Failed to check if cdc is enabled: %s\n", err)
	}

	users := ct["dbo_users"]
	fromLSN = users.startLsn
	// toLSN = users.endLsn

	// get next lsn
	// if err := db.QueryRowContext(context.TODO(),
	//            "SELECT sys.fn_cdc_increment_lsn(@p1)", sql.Named("p1", lastLSN),
	//        ).Scan(&fromLSN); err != nil {
	//            log.Fatalf("Error incrementing LSN: %s", err)
	//        }

	for {
		time.Sleep(3 * time.Second)

		// Get current max LSN so we have a moving upper bound
		if err := db.QueryRowContext(context.TODO(), "SELECT sys.fn_cdc_get_max_lsn()").Scan(&toLSN); err != nil {
			log.Fatalf("Error getting max LSN: %s", err)
		}
		if string(fromLSN) == string(toLSN) {
			fmt.Println("Reachd the end, waiting for change...")
			continue
		}

		q := fmt.Sprintf(`SELECT * FROM cdc.fn_cdc_get_all_changes_%s(@fromLSN, @toLSN, 'all')`, users.captureInstance)
		rows, err := db.QueryContext(context.TODO(), q, sql.Named("fromLSN", fromLSN), sql.Named("toLSN", toLSN))
		if err != nil {
			log.Fatalf("Error querying changes: %s", err)
		}

		for rows.Next() {
			var (
				lsn    []byte
				seqval []byte
				op     int
				mask   []byte
				id     int
				name   string
			)

			if err := rows.Scan(&lsn, &seqval, &op, &mask, &id, &name); err != nil {
				log.Printf("Failed to scan row: %s", err)
				continue
			}

			operation := map[int]string{
				1: "DELETE",
				2: "INSERT",
				3: "UPDATE (before)",
				4: "UPDATE (after)",
			}[op]

			fmt.Printf("LSN: %x | Operation: %s | ID: %d | Name: %s\n", lsn, operation, id, name)
			fromLSN = lsn
		}
		rows.Close()
	}

}

func cdcEnabled(db *sql.DB) (map[string]*changeTable, error) {
	rows, err := db.Query("SELECT capture_instance, start_lsn, end_lsn FROM cdc.change_tables;")
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	results := make(map[string]*changeTable)
	for rows.Next() {
		var ct changeTable
		if err := rows.Scan(&ct.captureInstance, &ct.startLsn, &ct.endLsn); err != nil {
			log.Printf("Failed to scan row: %s\n", err)
			continue
		}
		results[ct.captureInstance] = &ct
	}

	return results, nil
}

func printUsers(db *sql.DB) {
	query := `SELECT __$start_lsn, __$operation, id, name FROM cdc.dbo_users_CT ORDER BY __$start_lsn;`
	rows, err := db.Query(query)
	if err != nil {
		log.Fatalf("Query failed: %s", err)
	}
	defer rows.Close()

	for rows.Next() {
		var lsn []byte
		var op int
		var id int
		var name string

		if err := rows.Scan(&lsn, &op, &id, &name); err != nil {
			log.Printf("Failed to scan row: %s", err)
			continue
		}

		operation := map[int]string{
			1: "DELETE",
			2: "INSERT",
			3: "UPDATE (before)",
			4: "UPDATE (after)",
		}[op]

		fmt.Printf("LSN: %x | Operation: %s | ID: %d | Name: %s\n", lsn, operation, id, name)
	}
}

// getMinLSN acts as a starting point for the first query
func getMinLSN(db *sql.DB) ([]byte, error) {
	var minLSN []byte
	err := db.QueryRow("SELECT sys.fn_cdc_get_min_lsn('dbo_users')").Scan(&minLSN)
	if err != nil {
		return nil, fmt.Errorf("get min LSN: %w", err)
	}
	return minLSN, nil
}

func getMaxLSN(db *sql.DB) ([]byte, error) {
	var lsn []byte
	err := db.QueryRow("SELECT sys.fn_cdc_get_max_lsn()").Scan(&lsn)
	return lsn, err
}
