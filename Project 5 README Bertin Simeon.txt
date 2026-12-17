Project 5 README | Bertin Simeon
Project Overview
This Go application uses Fyne, SQLite, and Excel workbook data to explore technology occupations, salaries by state, remote-work potential, and the estimated time needed to reach the state-specific cost of the American Dream reported by Visual Capitalist. This is an expansion upon Project 4. The motivation behind this program is to answer the question of “Is the American Dream possible to achieve?” which is becoming a more prominent question day by day due to the state of the economy but more specifically, the CS job market.
How to Run the Program
1. Install the necessary dependencies
2. Ensure the necessary excel files are in the directory
3. Run the program (I found the program worked best running it through gitbash)
The application uses an embedded SQLite database when it starts normally. The Excel workbooks are needed when rebuilding the database.
Using the Application
1. Tech Jobs & Salaries
Choose a state and enter a minimum median annual salary, then select “Find Qualifying Tech Jobs.” The list shows Computer and Mathematical occupations with BLS codes beginning with 15- that meet the salary amount. Select a job to view its estimated employment and wage figures: entry level (A_PCT10), next level (A_PCT25), median (A_MEDIAN), very senior (A_PCT75), and top earners (A_PCT90). The median salary is highlighted in green.
2. Years to American Dream
Choose a state and a technology occupation. The program estimates how many working years are needed to reach that state's American Dream cost. It assumes 2 years at A_PCT10, 7 years at A_PCT25, 11 years at A_MEDIAN, and then A_PCT75 for the remaining years.
3. State Affordability Analysis
Choose a state to compare its American Dream cost with the average median salary across the available technology occupations. The result is a comparison measure showing how many average annual median salaries equal the target cost. It does not mean that a worker can save an entire gross salary each year.
4. Retirement Decisions
Choose an occupation and compare two state scenarios. Adjust the percentage of gross wages counted toward the target to see how the savings assumption changes the estimated timeline. The program reports which scenario reaches the target sooner and the estimated difference in years.
Remote Work Potential (My Chosen Added Metric)
Each occupation is classified as High, Medium, or Low based on its typical work activities. High generally describes work that can often be completed using a computer and remote digital tools. Medium describes work that may combine computer-based tasks with coordination or on-site needs. Low describes work that commonly requires equipment, hands-on troubleshooting, or in-person support. These are general occupational estimates, not guarantees that a specific employer offers remote work. What inspired this was the scenario of working remotely for a company centered in Boston while living somewhere that has a lower relative cost of living. The reverse also applies as my professor pointed out for instances where someone might live in a higher income area with their spouse but chooses to work remotely for a company in a state with less pay available.
Project Decisions & Additional Analysis
The additional analysis compares two state choices while keeping the occupation the same. It considers both the state's wage data and its American Dream target cost. The user can also change the share of gross wages counted toward the target. This demonstrates how a decision such as choosing where to work or changing the savings percentage can shorten or lengthen the estimated time needed to reach the target. 
Data Notes & Limitations
* The program imports BLS salary data and state-specific American Dream costs from the included Excel workbooks.
* Suppressed BLS values are treated as unavailable rather than being interpreted as zero.
* Remote-work classifications are estimates based on occupation titles and typical duties; they are not BLS-provided values.
* The retirement calculations are simplified estimates. They do not account for taxes, investment returns, inflation, debt, or personal expenses.
* The included data sources may cover different reporting periods.
Files Required to Rebuild the Database
* BLSsalaryDara2025.xlsx
*  AmericanDreamCost.xlsx
*  RentPer10SquareFt2026.xlsx
* Homepriceindex.xlsx
*  The generated database is stored at database/economic_data.db and is embedded into the application.

Forgot to add comments at the end of the project

