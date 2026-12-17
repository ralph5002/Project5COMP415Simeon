# Project 5: Technology Careers, Remote Work & The American Dream

**Author:** Bertin Simeon

## Project Overview

This program uses Go, Fyne, SQLite, and Excel workbooks to explore technology salaries, the cost of the Visual Capitalist version of the American Dream, and how career and financial decisions can affect the estimated time needed to reach that cost.

The project uses three Go packages:
- `main`: starts the program and provides the optional database rebuild command.
- `database`: imports spreadsheet data, creates and queries SQLite tables, and classifies remote-work potential.
- `gui`: builds the Fyne graphical user interface.

## Files Needed

Keep these Excel workbooks in the project root when rebuilding the database:
- `BLSsalaryDara2025.xlsx`
- `AmericanDreamCost.xlsx`
- `RentPer10SquareFt2026.xlsx`
- `homepriceindex.xlsx`

The generated SQLite database is stored at `database/economic_data.db` and embedded into the application with `//go:embed`. The application reads its data from SQLite at runtime rather than opening the Excel workbooks directly.

## How to Run

1. Install Go and ensure the required Fyne and SQLite build dependencies are available. The SQLite driver uses CGO, so a C compiler may be required.
2. From this project folder, rebuild the database after changing any Excel workbook:
   ```bash
   go run . -build-db
   ```
3. Start the application:
   ```bash
   go run .
   ```
4. The normal application run uses the embedded database. The Excel files are only needed when rebuilding it.

## How to Use Each Tab

### 1. Tech Jobs & Salaries

- Choose a state code.
- Enter a minimum median annual salary and select **Find Qualifying Tech Jobs**.
- The list displays Computer and Mathematical occupations with BLS occupation codes beginning with `15-` whose median salary meets the selected amount.
- Select an occupation to view estimated employment (`TOT_EMP`) and the BLS annual wage percentiles: entry level (`A_PCT10`), next level (`A_PCT25`), median (`A_MEDIAN`), very senior (`A_PCT75`), and top earners (`A_PCT90`).
- The median salary is highlighted in green.
- The list and details also show the occupation's estimated Remote Work Potential: High, Medium, or Low.

### 2. Years to American Dream

- Choose a state and a technology occupation.
- The program displays the Visual Capitalist target cost for the state and estimates how many working years are needed to reach that amount.
- The required progression is 2 years at `A_PCT10`, 7 years at `A_PCT25`, 11 years at `A_MEDIAN`, and all remaining years at `A_PCT75`.
- The result uses the assignment's color ranges: green for fewer than 38 years, blue for 38 to fewer than 43 years, yellow for 43 to fewer than 50 years, and orange for 50 or more years.

### 3. State Affordability Analysis

- Choose a state.
- The program compares that state's American Dream cost with the average median salary across the available `15-XXXX` occupations.
- The ratio is expressed as the number of average annual median salaries equal to the target cost. It is a comparison metric, not a claim that a worker can save an entire gross salary every year.

### 4. Retirement Decisions

- Choose a profession's state for Scenario A and a second state for Scenario B.
- Select an occupation that is available in both states.
- Adjust the percentage of gross wages counted toward the target.
- The program compares the two state-specific BLS salary profiles and the two state-specific American Dream costs. It then reports which state scenario reaches the target sooner and the estimated difference in years.
- The selected occupation's Remote Work Potential is shown as context.

This tab addresses how a specific decision—working in one state rather than another, or changing the share of wages counted toward the goal—can shorten or lengthen the estimated timeline.

## Remote Work Potential: Classification and Limitations

The `remote_work_potential` database table stores one classification per BLS occupation code:
- **High:** primarily computer-based work that can often be completed with remote digital tools.
- **Medium:** a mix of computer-based work and coordination, infrastructure, or employer-specific on-site needs.
- **Low:** work commonly involving on-site equipment, hands-on troubleshooting, or direct in-person support.

These classifications are broad estimates based on occupation titles and typical work activities. They are not supplied by the BLS workbook and do not guarantee that a particular employer offers remote work. They also do not assume that a worker can automatically earn a high-cost-city wage while living in a lower-cost state. The retirement comparison uses the BLS wage data for each selected state instead of inventing a location-independent remote salary.

## Database Design and Data Decisions

- `states` stores state codes and names.
- `salaries` stores the BLS employment and wage percentile data.
- `american_dream_costs` stores the state-specific target cost from `AmericanDreamCost.xlsx`.
- `remote_work_potential` stores the estimated High/Medium/Low classification and a short explanation.
- `rent_prices` and `home_prices` preserve the rent and home-price data already included with the Project 4 workbooks.
- Foreign keys connect state-specific records to `states`.
- BLS suppressed values such as `*`, `**`, and `#` are stored as SQL NULL rather than as zero.
- Salary searches use the state-level BLS row so metropolitan-area rows do not appear as duplicate statewide occupations.

## Calculation Assumptions and How to Interpret Results

The main American Dream calculation follows the exact career progression described in the assignment. The Retirement Decisions tab adds a savings assumption: the slider controls the share of each gross wage counted toward the target. At 100%, it matches the assignment's simplified assumption that all gross wages count. Lower percentages show how saving less of gross wages extends the timeline.

These are simplified comparisons, not personal financial or retirement advice. They do not model taxes, investment returns, inflation, debt, raises within a percentile stage, health costs, or individual household spending. The target itself is the Visual Capitalist estimate, not a complete measure of every person's goals.

## Additional Analysis for Professor Approval

The additional analysis is a **two-state career decision comparison**. It holds the occupation constant, compares the state's BLS salary percentiles and American Dream target costs, and calculates how many years are gained or lost by choosing one state over the other. The user can also change the savings percentage to see how that decision changes the result. This analysis is intended to be shown to the professor for approval as required by the project instructions.

## Data Oddities

- The American Dream workbook stores costs as text with dollar signs and an `M` suffix; the import converts these values into numeric dollars.
- The American Dream workbook uses labels such as `Washington, DC` and `Nation Wide`, which need to be mapped to state codes.
- BLS wage files include suppressed percentile values and multiple geographic rows. Suppressed values are treated as unavailable, and the GUI queries the state-level row for state comparisons.
- The BLS file is a 2025 wage dataset, while the included rent workbook is labeled for 2026. The sources therefore do not all represent the same reporting period.

## Items to Verify Before Submission

- The additional analysis should be demonstrated to the professor and approved.
- Run the program on the class machine to confirm Fyne's native GUI dependencies are installed.
- If the professor performs a WebAssembly build, verify the SQLite driver and Fyne platform support in that target environment. The embedded database avoids requiring a separate database file at runtime, but it does not by itself guarantee that every native dependency works in WebAssembly.
