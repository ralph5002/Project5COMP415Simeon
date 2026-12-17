package database

import (
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"github.com/xuri/excelize/v2"
)

// Embedded SQLite database so the binary/WASM build works without external DB files at runtime.
//
//go:embed economic_data.db
var EmbeddedDB []byte

type StateInfo struct {
	Code string
	Name string
}

type TechJobInfo struct {
	OccCode         string
	OccTitle        string
	State           string
	TotEmp          sql.NullInt64
	Pct10           sql.NullFloat64
	Pct25           sql.NullFloat64
	Median          sql.NullFloat64
	Pct75           sql.NullFloat64
	Pct90           sql.NullFloat64
	RemotePotential string
}

type DreamCostInfo struct {
	StateCode     string
	StateName     string
	Rank          int
	CostInDollars float64
}

var allStates = []StateInfo{
	{"AL", "Alabama"}, {"AK", "Alaska"}, {"AZ", "Arizona"}, {"AR", "Arkansas"},
	{"CA", "California"}, {"CO", "Colorado"}, {"CT", "Connecticut"}, {"DE", "Delaware"},
	{"FL", "Florida"}, {"GA", "Georgia"}, {"HI", "Hawaii"}, {"ID", "Idaho"},
	{"IL", "Illinois"}, {"IN", "Indiana"}, {"IA", "Iowa"}, {"KS", "Kansas"},
	{"KY", "Kentucky"}, {"LA", "Louisiana"}, {"ME", "Maine"}, {"MD", "Maryland"},
	{"MA", "Massachusetts"}, {"MI", "Michigan"}, {"MN", "Minnesota"}, {"MS", "Mississippi"},
	{"MO", "Missouri"}, {"MT", "Montana"}, {"NE", "Nebraska"}, {"NV", "Nevada"},
	{"NH", "New Hampshire"}, {"NJ", "New Jersey"}, {"NM", "New Mexico"}, {"NY", "New York"},
	{"NC", "North Carolina"}, {"ND", "North Dakota"}, {"OH", "Ohio"}, {"OK", "Oklahoma"},
	{"OR", "Oregon"}, {"PA", "Pennsylvania"}, {"RI", "Rhode Island"}, {"SC", "South Carolina"},
	{"SD", "South Dakota"}, {"TN", "Tennessee"}, {"TX", "Texas"}, {"UT", "Utah"},
	{"VT", "Vermont"}, {"VA", "Virginia"}, {"WA", "Washington"}, {"WV", "West Virginia"},
	{"WI", "Wisconsin"}, {"WY", "Wyoming"},
	{"DC", "District of Columbia"},
	{"PR", "Puerto Rico"},
	{"US", "Nationwide"},
}

// OpenEmbeddedDB writes the embedded SQLite database to a temp file and opens it.
func OpenEmbeddedDB() (*sql.DB, func(), error) {
	tmpFile, err := os.CreateTemp("", "economic_data_*.db")
	if err != nil {
		return nil, nil, fmt.Errorf("create temp db: %w", err)
	}
	tmpPath := tmpFile.Name()
	if _, err := tmpFile.Write(EmbeddedDB); err != nil {
		tmpFile.Close()
		_ = os.Remove(tmpPath)
		return nil, nil, fmt.Errorf("write embedded db: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return nil, nil, fmt.Errorf("close temp db: %w", err)
	}

	db, err := sql.Open("sqlite3", tmpPath)
	if err != nil {
		_ = os.Remove(tmpPath)
		return nil, nil, fmt.Errorf("open sqlite db: %w", err)
	}
	cleanup := func() {
		_ = db.Close()
		_ = os.Remove(tmpPath)
	}
	return db, cleanup, nil
}

// BuildDatabaseFromWorkbooks creates and populates economic_data.db from the Excel workbooks.
func BuildDatabaseFromWorkbooks(dbPath string) error {
	_ = os.Remove(dbPath)
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA synchronous = NORMAL;",
		"PRAGMA temp_store = MEMORY;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			return err
		}
	}

	schema := `
	CREATE TABLE IF NOT EXISTS states (
		state_code TEXT PRIMARY KEY,
		state_name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS salaries (
		salary_id INTEGER PRIMARY KEY AUTOINCREMENT,
		state_code TEXT NOT NULL,
		area_title TEXT NOT NULL,
		occ_code TEXT NOT NULL,
		occ_title TEXT NOT NULL,
		o_group TEXT,
		tot_emp INTEGER,
		h_mean REAL,
		a_mean REAL,
		h_median REAL,
		a_median REAL,
		a_pct10 REAL,
		a_pct25 REAL,
		a_pct75 REAL,
		a_pct90 REAL,
		FOREIGN KEY (state_code) REFERENCES states(state_code)
	);

	CREATE TABLE IF NOT EXISTS rent_prices (
		rent_id INTEGER PRIMARY KEY AUTOINCREMENT,
		state_code TEXT NOT NULL,
		metro_name TEXT NOT NULL,
		period TEXT NOT NULL,
		rent_value REAL,
		preceding_period REAL,
		year_ago REAL,
		FOREIGN KEY (state_code) REFERENCES states(state_code)
	);

	CREATE TABLE IF NOT EXISTS home_prices (
		hpi_id INTEGER PRIMARY KEY AUTOINCREMENT,
		state_code TEXT NOT NULL,
		level TEXT NOT NULL,
		place_name TEXT NOT NULL,
		place_id TEXT NOT NULL,
		hpi_type TEXT,
		hpi_flavor TEXT,
		frequency TEXT,
		yr INTEGER NOT NULL,
		period INTEGER NOT NULL,
		index_nsa REAL,
		index_sa REAL,
		FOREIGN KEY (state_code) REFERENCES states(state_code)
	);

	CREATE TABLE IF NOT EXISTS remote_work_potential (
		occ_code TEXT PRIMARY KEY,
		occ_title TEXT NOT NULL,
		potential TEXT NOT NULL CHECK (potential IN ('High', 'Medium', 'Low')),
		rationale TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS american_dream_costs (
		dream_id INTEGER PRIMARY KEY AUTOINCREMENT,
		state_code TEXT NOT NULL,
		dream_rank INTEGER NOT NULL,
		cost_in_millions REAL NOT NULL,
		cost_in_dollars REAL NOT NULL,
		FOREIGN KEY (state_code) REFERENCES states(state_code)
	);

	CREATE INDEX IF NOT EXISTS idx_salary_state_occ ON salaries(state_code, occ_code);
	CREATE INDEX IF NOT EXISTS idx_rent_state ON rent_prices(state_code);
	CREATE INDEX IF NOT EXISTS idx_home_state_yr ON home_prices(state_code, yr);
	CREATE INDEX IF NOT EXISTS idx_dream_state ON american_dream_costs(state_code);
	`
	if _, err := db.Exec(schema); err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	validStates := make(map[string]bool, len(allStates))
	nameToCode := make(map[string]string, len(allStates))
	for _, s := range allStates {
		if _, err := tx.Exec("INSERT INTO states (state_code, state_name) VALUES (?, ?)", s.Code, s.Name); err != nil {
			return err
		}
		validStates[s.Code] = true
		nameToCode[strings.ToLower(s.Name)] = s.Code
	}
	nameToCode["washington, dc"] = "DC"
	nameToCode["nation wide"] = "US"
	nameToCode["nationwide"] = "US"

	if err := loadSalaries(tx, "BLSsalaryDara2025.xlsx", validStates); err != nil {
		return err
	}
	if err := loadRent(tx, "RentPer10SquareFt2026.xlsx", validStates); err != nil {
		return err
	}
	if err := loadHomePrices(tx, "homepriceindex.xlsx", validStates); err != nil {
		return err
	}
	if err := loadAmericanDream(tx, "AmericanDreamCost.xlsx", nameToCode); err != nil {
		return err
	}
	if err := loadRemoteWorkPotential(tx); err != nil {
		return err
	}

	return tx.Commit()
}

func loadSalaries(tx *sql.Tx, filename string, validStates map[string]bool) error {
	f, err := excelize.OpenFile(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	rows, err := f.GetRows("state_M2025_dl")
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT INTO salaries (
			state_code, area_title, occ_code, occ_title, o_group,
			tot_emp, h_mean, a_mean, h_median, a_median,
			a_pct10, a_pct25, a_pct75, a_pct90
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i, row := range rows {
		if i == 0 || len(row) < 10 {
			continue
		}
		areaTitle := getCell(row, 1)
		stateCode := strings.ToUpper(getCell(row, 3))
		if !validStates[stateCode] {
			continue
		}
		_, err := stmt.Exec(
			stateCode, areaTitle, getCell(row, 8), getCell(row, 9), getCell(row, 10),
			parseNullInt(getCell(row, 11)),
			parseNullFloat(getCell(row, 17)),
			parseNullFloat(getCell(row, 18)),
			parseNullFloat(getCell(row, 22)),
			parseNullFloat(getCell(row, 27)),
			parseNullFloat(getCell(row, 25)),
			parseNullFloat(getCell(row, 26)),
			parseNullFloat(getCell(row, 28)),
			parseNullFloat(getCell(row, 29)),
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func loadRent(tx *sql.Tx, filename string, validStates map[string]bool) error {
	f, err := excelize.OpenFile(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	rows, err := f.GetRows("RentPerSquareFootAug2026")
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT INTO rent_prices (
			state_code, metro_name, period, rent_value, preceding_period, year_ago
		) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i, row := range rows {
		if i < 2 || len(row) < 3 {
			continue
		}
		metro := getCell(row, 0)
		period := getCell(row, 1)
		val := parseNullFloat(getCell(row, 2))
		prev := parseNullFloat(getCell(row, 3))
		yrAgo := parseNullFloat(getCell(row, 4))

		for _, st := range extractStateCodes(metro, validStates) {
			if _, err := stmt.Exec(st, metro, period, val, prev, yrAgo); err != nil {
				return err
			}
		}
	}
	return nil
}

func loadHomePrices(tx *sql.Tx, filename string, validStates map[string]bool) error {
	f, err := excelize.OpenFile(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	rows, err := f.GetRows("hpi_master")
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT INTO home_prices (
			state_code, level, place_name, place_id, hpi_type, hpi_flavor,
			frequency, yr, period, index_nsa, index_sa
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i, row := range rows {
		if i == 0 || len(row) < 9 {
			continue
		}
		yr, err := strconv.Atoi(cleanNum(getCell(row, 6)))
		if err != nil || yr != 2026 {
			continue
		}
		period, err := strconv.Atoi(cleanNum(getCell(row, 7)))
		if err != nil {
			continue
		}
		level := getCell(row, 3)
		placeName := getCell(row, 4)
		placeID := getCell(row, 5)

		var states []string
		switch level {
		case "State", "Puerto Rico":
			code := strings.ToUpper(placeID)
			if validStates[code] {
				states = []string{code}
			}
		case "USA or Census Division":
			if strings.ToUpper(placeID) == "USA" {
				states = []string{"US"}
			}
		case "MSA":
			states = extractStateCodes(placeName, validStates)
		}

		for _, st := range states {
			_, err := stmt.Exec(
				st, level, placeName, placeID,
				getCell(row, 0), getCell(row, 1), getCell(row, 2),
				yr, period,
				parseNullFloat(getCell(row, 8)),
				parseNullFloat(getCell(row, 9)),
			)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func loadAmericanDream(tx *sql.Tx, filename string, nameToCode map[string]string) error {
	f, err := excelize.OpenFile(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`
		INSERT INTO american_dream_costs (
			state_code, dream_rank, cost_in_millions, cost_in_dollars
		) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i, row := range rows {
		if i == 0 || len(row) < 3 {
			continue
		}
		rank, _ := strconv.Atoi(cleanNum(getCell(row, 0)))
		stateLabel := strings.ToLower(getCell(row, 1))
		code, ok := nameToCode[stateLabel]
		if !ok {
			continue
		}
		rawCost := getCell(row, 2)
		cleaned := strings.ReplaceAll(rawCost, "$", "")
		cleaned = strings.ToUpper(strings.TrimSpace(cleaned))
		cleaned = strings.TrimSuffix(cleaned, "M")
		cleaned = cleanNum(cleaned)

		millions, err := strconv.ParseFloat(cleaned, 64)
		if err != nil {
			continue
		}
		dollars := millions * 1_000_000.0
		if _, err := stmt.Exec(code, rank, millions, dollars); err != nil {
			return err
		}
	}
	return nil
}

// loadRemoteWorkPotential creates a transparent classification for each BLS technology occupation.
func loadRemoteWorkPotential(tx *sql.Tx) error {
	rows, err := tx.Query(`SELECT DISTINCT occ_code, occ_title FROM salaries WHERE occ_code LIKE '15-%'`)
	if err != nil {
		return err
	}
	defer rows.Close()

	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO remote_work_potential (occ_code, occ_title, potential, rationale) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	type occupation struct {
		code  string
		title string
	}
	var occupations []occupation
	for rows.Next() {
		var item occupation
		if err := rows.Scan(&item.code, &item.title); err != nil {
			rows.Close()
			return err
		}
		occupations = append(occupations, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	// Insert after closing the read cursor so the transaction does not hold a table read lock.
	for _, item := range occupations {
		level, reason := classifyRemoteWork(item.title)
		if _, err := stmt.Exec(item.code, item.title, level, reason); err != nil {
			return err
		}
	}
	return nil
}

// classifyRemoteWork estimates how much of a job's usual work can be performed remotely.
// This is a broad occupational estimate, not a guarantee about a particular employer.
func classifyRemoteWork(title string) (string, string) {
	t := strings.ToLower(title)
	lowTerms := []string{"repairer", "installer", "operator", "user support", "network support", "computer, automated teller", "computer numerically controlled"}
	for _, term := range lowTerms {
		if strings.Contains(t, term) {
			return "Low", "The work commonly involves on-site equipment, hands-on troubleshooting, or direct in-person support."
		}
	}
	highTerms := []string{"software developer", "software quality assurance", "web developer", "web and digital interface", "data scientist", "database architect", "database administrator", "information security analyst", "computer systems analyst", "computer programmer", "operations research analyst", "statistician", "mathematician", "actuary"}
	for _, term := range highTerms {
		if strings.Contains(t, term) {
			return "High", "The work is primarily computer-based and can often be completed using remote digital tools."
		}
	}
	mediumTerms := []string{"network architect", "computer network", "systems administrator", "computer and information research", "computer occupations, all other", "geospatial", "cartographer", "analyst"}
	for _, term := range mediumTerms {
		if strings.Contains(t, term) {
			return "Medium", "The work mixes computer-based tasks with coordination, infrastructure, or employer-specific on-site needs."
		}
	}
	return "Medium", "The occupation may combine remote-capable computer work with tasks or employer requirements that vary by workplace."
}

// QueryRemoteWorkPotential returns the saved remote-work classification for an occupation.
func QueryRemoteWorkPotential(db *sql.DB, occCode string) (string, error) {
	var potential string
	err := db.QueryRow(`SELECT potential FROM remote_work_potential WHERE occ_code = ?`, occCode).Scan(&potential)
	return potential, err
}

func QueryQualifyingTechJobs(db *sql.DB, stateCode string, minMedian float64) ([]TechJobInfo, error) {
	rows, err := db.Query(`
		SELECT s.occ_code, s.occ_title, s.state_code, s.tot_emp, s.a_pct10, s.a_pct25,
		       s.a_median, s.a_pct75, s.a_pct90, COALESCE(r.potential, 'Medium')
		FROM salaries s
		JOIN states st ON st.state_code = s.state_code AND st.state_name = s.area_title
		LEFT JOIN remote_work_potential r ON r.occ_code = s.occ_code
		WHERE s.state_code = ?
		  AND s.occ_code LIKE '15-%'
		  AND s.a_median IS NOT NULL
		  AND s.a_median >= ?
		ORDER BY s.a_median DESC`, stateCode, minMedian)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []TechJobInfo
	for rows.Next() {
		var item TechJobInfo
		if err := rows.Scan(
			&item.OccCode, &item.OccTitle, &item.State,
			&item.TotEmp, &item.Pct10, &item.Pct25, &item.Median, &item.Pct75, &item.Pct90,
			&item.RemotePotential,
		); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

func QueryTechJobForState(db *sql.DB, stateCode, occCode string) (TechJobInfo, error) {
	var item TechJobInfo
	err := db.QueryRow(`
		SELECT s.occ_code, s.occ_title, s.state_code, s.tot_emp, s.a_pct10, s.a_pct25,
	       s.a_median, s.a_pct75, s.a_pct90, COALESCE(r.potential, 'Medium')
	FROM salaries s
	JOIN states st ON st.state_code = s.state_code AND st.state_name = s.area_title
	LEFT JOIN remote_work_potential r ON r.occ_code = s.occ_code
	WHERE s.state_code = ? AND s.occ_code = ?
	LIMIT 1`, stateCode, occCode).Scan(
		&item.OccCode, &item.OccTitle, &item.State,
		&item.TotEmp, &item.Pct10, &item.Pct25, &item.Median, &item.Pct75, &item.Pct90,
		&item.RemotePotential,
	)
	return item, err
}

func QueryDreamCost(db *sql.DB, stateCode string) (DreamCostInfo, error) {
	var info DreamCostInfo
	err := db.QueryRow(`
		SELECT d.state_code, s.state_name, d.dream_rank, d.cost_in_dollars
		FROM american_dream_costs d
		JOIN states s ON d.state_code = s.state_code
		WHERE d.state_code = ?
		LIMIT 1`, stateCode).Scan(&info.StateCode, &info.StateName, &info.Rank, &info.CostInDollars)
	if err == sql.ErrNoRows {
		err = db.QueryRow(`
			SELECT d.state_code, s.state_name, d.dream_rank, d.cost_in_dollars
			FROM american_dream_costs d
			JOIN states s ON d.state_code = s.state_code
			WHERE d.state_code = 'US'
			LIMIT 1`).Scan(&info.StateCode, &info.StateName, &info.Rank, &info.CostInDollars)
	}
	return info, err
}

func extractStateCodes(location string, validStates map[string]bool) []string {
	idx := strings.LastIndex(location, ",")
	if idx == -1 {
		return nil
	}
	statePart := strings.TrimSpace(location[idx+1:])
	if parenIdx := strings.Index(statePart, "("); parenIdx != -1 {
		statePart = strings.TrimSpace(statePart[:parenIdx])
	}
	parts := strings.Split(statePart, "-")
	var out []string
	seen := make(map[string]bool)
	for _, p := range parts {
		code := strings.ToUpper(strings.TrimSpace(p))
		if validStates[code] && !seen[code] {
			seen[code] = true
			out = append(out, code)
		}
	}
	return out
}

func getCell(row []string, idx int) string {
	if idx < len(row) {
		return strings.TrimSpace(row[idx])
	}
	return ""
}

func cleanNum(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), ",", "")
}

func parseNullFloat(raw string) sql.NullFloat64 {
	raw = cleanNum(raw)
	if raw == "" || raw == "*" || raw == "**" || raw == "#" || raw == "." {
		return sql.NullFloat64{Valid: false}
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return sql.NullFloat64{Valid: false}
	}
	return sql.NullFloat64{Float64: v, Valid: true}
}

func parseNullInt(raw string) sql.NullInt64 {
	raw = cleanNum(raw)
	if raw == "" || raw == "*" || raw == "**" || raw == "#" || raw == "." {
		return sql.NullInt64{Valid: false}
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: int64(v), Valid: true}
}
