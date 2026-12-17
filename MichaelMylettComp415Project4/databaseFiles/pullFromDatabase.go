package databaseFiles

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

//go:embed Demo.db
var database []byte       // this took me longer than I'd like to admit to figure out
type StateOption struct { //AI generated structs
	Code        string //state code
	DisplayName string //actual name in old tables
	DreamName   string //actual name in dream table (different from displayname due to some names in that table having typos)
}
type TechJob struct {
	OccCode  string
	OccTitle string
	TotEmp   string
	Pct10    float64
	Pct10Raw string
	Pct25    float64
	Pct25Raw string
	Median   float64
	MedRaw   string
	Pct75    float64
	Pct75Raw string
	Pct90    float64
	Pct90Raw string
}
type MetroRent struct {
	MetroName      string
	Period         string
	RentPer10SqFt  int
	Annual1000SqFt float64
}

/*func OpenDatabase() { //this does not work at all
	database, err := sql.Open("sqlite3", "Demo.db")
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()
}*/

func OpenEmbeddedDatabase() (*sql.DB, func(), error) { //this function is partially AI, I had issues with troubleshooting the database
	tmpDir, err := os.MkdirTemp("", "project4-db-*") //this method is needed to open the embedded file
	if err != nil {
		return nil, nil, fmt.Errorf("create temp dir: %w", err)
	}
	dbPath := filepath.Join(tmpDir, "Demo.db")
	if err := os.WriteFile(dbPath, database, 0o600); err != nil {
		_ = os.RemoveAll(tmpDir)
		return nil, nil, fmt.Errorf("write embedded Demo.db: %w", err)
	}

	db := OpenDataBase(dbPath)
	cleanup := func() {
		_ = db.Close()
		_ = os.RemoveAll(tmpDir)
	}
	return db, cleanup, nil
}

// ListStates was made with partial AI help due to me having issues running anything, only to realize a big part of that was excel file typos I missed
// Extra edit: I have now realized after setting this up that the excel with the typos was the one I wrote, not intentionally bad data
func ListStates(db *sql.DB) ([]StateOption, error) { // resolves typos in the excel files (VERY IMPORTANT), outputs slice of StateOption structs for later use
	rows, err := db.Query(`SELECT state_name, state_code FROM states ORDER BY state_code`) // not using ` causes weird issues sometimes
	if err != nil {
		log.Fatalf("list states error", err)
	}
	defer rows.Close()

	var stateOptionList []StateOption
	for rows.Next() {
		var rawName, code string
		if err := rows.Scan(&rawName, &code); err != nil {
			return nil, err
		}
		if code == "PR" { // ignore Puerto Rico because it is not in the new excel (also annoying)
			continue
		}
		display := strings.TrimSpace(rawName)
		if display == "Illinoi" { //fixes typo (this was annoying when I found out
			display = "Illinois"
		} else if display == "West Vigrinia" {
			display = "West Virginia"
		}
		dream := display
		if code == "DC" {
			display = "District of Columbia"
			dream = "Washington, DC"
		}
		stateOptionList = append(stateOptionList, StateOption{code, display, dream})
	}
	sort.Slice(stateOptionList, func(i, j int) bool {
		return stateOptionList[i].DisplayName < stateOptionList[j].DisplayName
	})
	return stateOptionList, rows.Err()
}

func fixStarsInCells(original string) float64 { //function for fixing the "bad data" we talked about last Thursday
	trimmed := strings.TrimSpace(original)
	if trimmed == "" || trimmed == "*" || trimmed == "**" || trimmed == "#" {
		return 0
	}
	trimmed = strings.TrimPrefix(trimmed, "$")     //found this command online
	trimmed = strings.ReplaceAll(trimmed, ",", "") //glad I found this command
	val, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0
	}
	return val
}

func GetTechJobsForState(db *sql.DB, stateCode string) ([]TechJob, error) {
	rows, err := db.Query(`
SELECT occ_code, occ_title, tot_emp, a_pct10, a_pct25, a_median, a_pct75, a_pct90
FROM salaries
WHERE prim_state = ?
  AND occ_code LIKE '15-%'
  AND occ_code != '15-0000'
ORDER BY occ_title ASC;`, stateCode) //gets all occ codes starting with 15 (I remember % is a placeholder from database class)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []TechJob //everything in this rows.Next is AI, but not anything below it
	for rows.Next() {  //runs through every row
		var j TechJob
		if err := rows.Scan( //did not know about this scan feature, will be very useful I think (inputs each row item into a variable/struct descriptor in order)
			&j.OccCode,
			&j.OccTitle,
			&j.TotEmp,
			&j.Pct10Raw,
			&j.Pct25Raw,
			&j.MedRaw,
			&j.Pct75Raw,
			&j.Pct90Raw,
		); err != nil {
			return nil, err
		}
		j.Pct10 = fixStarsInCells(j.Pct10Raw)
		j.Pct25 = fixStarsInCells(j.Pct25Raw)
		j.Median = fixStarsInCells(j.MedRaw)
		j.Pct75 = fixStarsInCells(j.Pct75Raw)
		j.Pct90 = fixStarsInCells(j.Pct90Raw)
		jobs = append(jobs, j)
	}
	return jobs, rows.Err() //looked this up, rows.Err() returns errors occuring while iterating through the results
}

func GetAmericanDreamDollars(db *sql.DB, dreamState string) (float64, error) {
	var dollars float64
	err := db.QueryRow(
		`SELECT costinmillions FROM americandream WHERE TRIM(TRIM(state), '"') = ?`, //Trim(Trim()) idea from AI, nothing else
		dreamState,
	).Scan(&dollars)
	return dollars, err
}

func GetMetroRentsForState(db *sql.DB, stateCode string) ([]MetroRent, error) {
	rows, err := db.Query(`SELECT name, period, value FROM rentdata ORDER BY value DESC;`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rents []MetroRent
	for rows.Next() {
		var rent MetroRent
		/*if err := rows.Scan(&rent.MetroName, &rent.Period, &rent.RentPer10SqFt); err != nil { //had minor issue with this, found this solution to check for errors with a scan
			return nil, err
		}*/
		parts := strings.Split(rent.MetroName, ",")
		if len(parts) < 2 {
			continue
		}
		fields := strings.Fields(strings.TrimSpace(parts[len(parts)-1]))
		if len(fields) == 0 {
			continue
		}
		matched := false
		for _, token := range strings.Split(fields[0], "-") {
			if strings.EqualFold(strings.TrimSpace(token), stateCode) { //found EqualFold for comparisons while ignoring letter case
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		rent.Annual1000SqFt = float64(rent.RentPer10SqFt) * 100 * 12
		rents = append(rents, rent)
	}
	return rents, rows.Err()
}

const totalMedianHomePrice = 363000.00 //using median house price of all houses in USA

func GetMedianHousePriceForState(db *sql.DB, stateName string) (float64, error) { //had to look up how to do this conceptually (wasn't sure how indexes worked at first)
	var usaIndex float64
	err := db.QueryRow(`
	SELECT AVG(index_nsa)
	FROM homeprices
	WHERE place_name = 'United States'
	AND yr = 2026
	AND index_nsa IS NOT NULL;`).Scan(&usaIndex)
	if err != nil || usaIndex <= 0 {
		return 0, err
	}

	var stateIndex float64
	err = db.QueryRow(`
	SELECT AVG(index_nsa)
	FROM homeprices
	WHERE place_name = ?
	AND yr = 2026
	AND index_nsa IS NOT NULL;`, stateName).Scan(&stateIndex)
	if err != nil || stateIndex <= 0 {
		return 0, err
	}

	return totalMedianHomePrice * (stateIndex / usaIndex), nil // I think this is right from what I looked up?
}
