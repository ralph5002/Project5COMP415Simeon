package gui

import (
	"database/sql"
	"fmt"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"Project4BertinSimeon/database"
)

var stateCodes = []string{
	"AL", "AK", "AZ", "AR", "CA", "CO", "CT", "DE", "FL", "GA",
	"HI", "ID", "IL", "IN", "IA", "KS", "KY", "LA", "ME", "MD",
	"MA", "MI", "MN", "MS", "MO", "MT", "NE", "NV", "NH", "NJ",
	"NM", "NY", "NC", "ND", "OH", "OK", "OR", "PA", "RI", "SC",
	"SD", "TN", "TX", "UT", "VT", "VA", "WA", "WV", "WI", "WY",
	"DC", "PR", "US",
}

// RunGUI creates the application tabs and opens the main window.
func RunGUI(db *sql.DB) {
	a := app.New()
	w := a.NewWindow("Project 5 - Tech Careers & American Dream Explorer")
	w.Resize(fyne.NewSize(1280, 820))

	tabs := container.NewAppTabs(
		container.NewTabItem("1. Tech Jobs & Salaries", buildTechSalaryTab(db)),
		container.NewTabItem("2. Years to American Dream", buildAmericanDreamTab(db)),
		container.NewTabItem("3. State Affordability Analysis", buildAffordabilityAnalysisTab(db)),
		container.NewTabItem("4. Retirement Decisions", buildRetirementDecisionTab(db)),
	)
	tabs.SetTabLocation(container.TabLocationTop)
	w.SetContent(tabs)
	w.ShowAndRun()
}

// buildTechSalaryTab lets the user filter occupations by state and median salary.
func buildTechSalaryTab(db *sql.DB) fyne.CanvasObject {
	stateSelect := widget.NewSelect(stateCodes, nil)
	stateSelect.SetSelected("MA")
	salaryEntry := widget.NewEntry()
	salaryEntry.SetText("90000")
	salaryEntry.SetPlaceHolder("Minimum median salary (example: 90000)")

	var matchedJobs []database.TechJobInfo
	jobList := widget.NewList(
		func() int { return len(matchedJobs) },
		func() fyne.CanvasObject { return widget.NewLabel("15-XXXX - Occupation - Median Salary") },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			j := matchedJobs[i]
			o.(*widget.Label).SetText(fmt.Sprintf("%s - %s (Median: %s | Remote: %s)", j.OccCode, j.OccTitle, formatCurrency(j.Median), j.RemotePotential))
		},
	)

	empLabel := widget.NewLabel("Number of Jobs in State (TOT_EMP): -")
	pct10Label := widget.NewLabel("Entry-Level Salary (A_PCT10): -")
	pct25Label := widget.NewLabel("Salary at Next Level (A_PCT25): -")
	medianText := canvas.NewText("Median Salary (A_MEDIAN): -", color.NRGBA{R: 34, G: 139, B: 34, A: 255})
	medianText.TextStyle = fyne.TextStyle{Bold: true}
	pct75Label := widget.NewLabel("Very Senior Salary (A_PCT75): -")
	pct90Label := widget.NewLabel("Top Earners (A_PCT90): -")
	remoteLabel := widget.NewLabel("Remote Work Potential: -")

	refreshList := func() {
		minSalary, err := strconv.ParseFloat(salaryEntry.Text, 64)
		if err != nil || minSalary < 0 {
			minSalary = 0
		}
		jobs, err := database.QueryQualifyingTechJobs(db, stateSelect.Selected, minSalary)
		if err != nil {
			matchedJobs = nil
			jobList.Refresh()
			return
		}
		matchedJobs = jobs
		jobList.Refresh()
		empLabel.SetText("Select an occupation to view its BLS employment and salary figures.")
	}

	jobList.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(matchedJobs) {
			return
		}
		j := matchedJobs[id]
		if j.TotEmp.Valid {
			empLabel.SetText(fmt.Sprintf("Number of Jobs in State (TOT_EMP): %s", formatInteger(j.TotEmp.Int64)))
		} else {
			empLabel.SetText("Number of Jobs in State (TOT_EMP): Suppressed / Not Available")
		}
		pct10Label.SetText("Entry-Level Salary (A_PCT10): " + formatCurrency(j.Pct10))
		pct25Label.SetText("Salary at Next Level (A_PCT25): " + formatCurrency(j.Pct25))
		medianText.Text = "Median Salary (A_MEDIAN): " + formatCurrency(j.Median)
		medianText.Refresh()
		pct75Label.SetText("Very Senior Salary (A_PCT75): " + formatCurrency(j.Pct75))
		pct90Label.SetText("Top Earners (A_PCT90): " + formatCurrency(j.Pct90))
		remoteLabel.SetText("Remote Work Potential: " + j.RemotePotential)
	}

	searchButton := widget.NewButton("Find Qualifying Tech Jobs", refreshList)
	stateSelect.OnChanged = func(string) { refreshList() }
	refreshList()

	controls := container.NewVBox(
		widget.NewLabelWithStyle("Filter Computer and Mathematical Occupations (BLS codes 15-XXXX)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(widget.NewLabel("State:"), stateSelect, widget.NewLabel("Minimum Median Salary ($):"), salaryEntry, searchButton),
		widget.NewLabel("Select a job from the list. The median salary is highlighted in green."),
	)
	details := container.NewVBox(empLabel, pct10Label, pct25Label, medianText, pct75Label, pct90Label, remoteLabel,
		widget.NewLabel("Remote potential is an occupational estimate, not a promise that an employer offers remote work."))
	split := container.NewHSplit(jobList, widget.NewCard("Selected Occupation Details", "BLS annual wage estimates", details))
	split.Offset = 0.55
	return container.NewBorder(controls, nil, nil, nil, split)
}

// buildAmericanDreamTab estimates the work years required to reach the selected state's target.
func buildAmericanDreamTab(db *sql.DB) fyne.CanvasObject {
	stateSelect := widget.NewSelect(stateCodes, nil)
	stateSelect.SetSelected("OH")
	var jobs []database.TechJobInfo
	jobSelect := widget.NewSelect([]string{}, nil)

	dreamTargetLabel := widget.NewLabel("American Dream Cost: -")
	yearsLabel := widget.NewLabel("Estimated Years of Work Needed: -")
	remoteLabel := widget.NewLabel("Remote Work Potential: -")
	statusBackground := canvas.NewRectangle(color.NRGBA{R: 230, G: 230, B: 230, A: 255})
	statusLabel := widget.NewLabelWithStyle("Retirement Timeline Status", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	recalculate := func() {
		idx := jobSelect.SelectedIndex()
		if idx < 0 || idx >= len(jobs) {
			return
		}
		job := jobs[idx]
		dreamInfo, err := database.QueryDreamCost(db, stateSelect.Selected)
		if err != nil {
			dreamTargetLabel.SetText("American Dream cost data is unavailable for this selection.")
			return
		}
		dreamTargetLabel.SetText(fmt.Sprintf("Visual Capitalist American Dream Cost (%s, rank #%d): $%.2f million", dreamInfo.StateName, dreamInfo.Rank, dreamInfo.CostInDollars/1_000_000))
		years := estimateYearsToDream(job, dreamInfo.CostInDollars, 1.0)
		yearsLabel.SetText(fmt.Sprintf("Estimated Years to Reach Target: %.1f years", years))
		remoteLabel.SetText("Remote Work Potential: " + job.RemotePotential)
		setRetirementTier(statusBackground, statusLabel, years)
	}

	loadJobs := func() {
		list, err := database.QueryQualifyingTechJobs(db, stateSelect.Selected, 0)
		if err != nil {
			jobs = nil
			jobSelect.Options = nil
			jobSelect.Refresh()
			return
		}
		jobs = list
		options := make([]string, len(jobs))
		for i, job := range jobs {
			options[i] = fmt.Sprintf("%s - %s", job.OccCode, job.OccTitle)
		}
		jobSelect.Options = options
		jobSelect.Refresh()
		if len(options) > 0 {
			jobSelect.SetSelected(options[0])
			recalculate()
		}
	}
	jobSelect.OnChanged = func(string) { recalculate() }
	stateSelect.OnChanged = func(string) { loadJobs() }
	loadJobs()

	return container.NewVBox(
		widget.NewLabelWithStyle("Estimated Years of Work to Afford the American Dream", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(widget.NewLabel("State:"), stateSelect, widget.NewLabel("Technology Occupation:"), jobSelect),
		dreamTargetLabel, yearsLabel, remoteLabel,
		container.NewStack(statusBackground, statusLabel),
		widget.NewLabel("Progression assumption: 2 years at A_PCT10, 7 years at A_PCT25, 11 years at A_MEDIAN, then A_PCT75."),
		widget.NewLabel("This assignment model adds gross wages toward the target; it does not subtract taxes or living expenses."),
	)
}

// buildAffordabilityAnalysisTab compares the target cost with typical tech salaries in a state.
func buildAffordabilityAnalysisTab(db *sql.DB) fyne.CanvasObject {
	stateSelect := widget.NewSelect(stateCodes, nil)
	stateSelect.SetSelected("MA")
	summary := widget.NewLabel("")

	updateAnalysis := func() {
		dreamInfo, dreamErr := database.QueryDreamCost(db, stateSelect.Selected)
		jobs, jobsErr := database.QueryQualifyingTechJobs(db, stateSelect.Selected, 0)
		if dreamErr != nil || jobsErr != nil {
			summary.SetText("The selected state's data could not be loaded.")
			return
		}
		var medianTotal float64
		var count int
		for _, job := range jobs {
			if job.Median.Valid {
				medianTotal += job.Median.Float64
				count++
			}
		}
		if count == 0 {
			summary.SetText("No median salary records are available for this state.")
			return
		}
		averageMedian := medianTotal / float64(count)
		multiple := dreamInfo.CostInDollars / averageMedian
		summary.SetText(fmt.Sprintf("State: %s (%s)\nAmerican Dream Cost: $%.2f million\nOccupations included: %d\nAverage median salary across those occupations: $%.0f\nDream cost divided by average annual median salary: %.1f annual salaries\n\nInterpretation: this is a comparison measure, not a prediction that one worker can save an entire salary each year.", dreamInfo.StateName, dreamInfo.StateCode, dreamInfo.CostInDollars/1_000_000, count, averageMedian, multiple))
	}
	stateSelect.OnChanged = func(string) { updateAnalysis() }
	updateAnalysis()
	return container.NewVBox(
		widget.NewLabelWithStyle("Additional Analysis: State-Level Affordability Comparison", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("This analysis compares the American Dream target with the average median wage across available 15-XXXX occupations."),
		container.NewHBox(widget.NewLabel("State:"), stateSelect), summary,
	)
}

// buildRetirementDecisionTab shows how state choice and the share of income saved change the timeline.
func buildRetirementDecisionTab(db *sql.DB) fyne.CanvasObject {
	jobState := widget.NewSelect(stateCodes, nil)
	jobState.SetSelected("MA")
	compareState := widget.NewSelect(stateCodes, nil)
	compareState.SetSelected("NE")
	jobSelect := widget.NewSelect([]string{}, nil)
	var jobs []database.TechJobInfo
	savingsSlider := widget.NewSlider(10, 100)
	savingsSlider.Step = 5
	savingsSlider.Value = 100
	savingsLabel := widget.NewLabel("Share of gross wages counted toward target: 100%")
	result := widget.NewLabel("")

	update := func() {
		idx := jobSelect.SelectedIndex()
		if idx < 0 || idx >= len(jobs) {
			result.SetText("Choose an occupation to compare the two state scenarios.")
			return
		}
		selected := jobs[idx]
		other, err := database.QueryTechJobForState(db, compareState.Selected, selected.OccCode)
		if err != nil {
			result.SetText(fmt.Sprintf("The occupation %s is not available in %s, so the comparison cannot be calculated.", selected.OccTitle, compareState.Selected))
			return
		}
		selectedDream, errA := database.QueryDreamCost(db, jobState.Selected)
		otherDream, errB := database.QueryDreamCost(db, compareState.Selected)
		if errA != nil || errB != nil {
			result.SetText("American Dream cost data is unavailable for one of the selected states.")
			return
		}
		rate := savingsSlider.Value / 100
		yearsA := estimateYearsToDream(selected, selectedDream.CostInDollars, rate)
		yearsB := estimateYearsToDream(other, otherDream.CostInDollars, rate)
		difference := yearsB - yearsA
		impact := "The comparison is effectively even."
		if difference > 0.05 {
			impact = fmt.Sprintf("Choosing %s instead of %s shortens the estimate by %.1f years.", jobState.Selected, compareState.Selected, difference)
		} else if difference < -0.05 {
			impact = fmt.Sprintf("Choosing %s instead of %s shortens the estimate by %.1f years.", compareState.Selected, jobState.Selected, -difference)
		}
		result.SetText(fmt.Sprintf("Occupation: %s (%s)\nRemote Work Potential: %s\nIncome counted toward target: %.0f%%\n\nScenario A — %s\nMedian salary: %s\nAmerican Dream target: $%.2f million\nEstimated years: %.1f\n\nScenario B — %s\nMedian salary: %s\nAmerican Dream target: $%.2f million\nEstimated years: %.1f\n\nDecision impact: %s\n\nImportant: Remote Work Potential describes how suitable the occupation may be for remote work. It does not assume a Boston-level wage can automatically be earned while living in Nebraska. The salary used is the BLS wage for each selected state.", selected.OccTitle, selected.OccCode, selected.RemotePotential, savingsSlider.Value, jobState.Selected, formatCurrency(selected.Median), selectedDream.CostInDollars/1_000_000, yearsA, compareState.Selected, formatCurrency(other.Median), otherDream.CostInDollars/1_000_000, yearsB, impact))
	}

	loadJobs := func() {
		list, err := database.QueryQualifyingTechJobs(db, jobState.Selected, 0)
		if err != nil {
			jobs = nil
			jobSelect.Options = nil
			jobSelect.Refresh()
			return
		}
		jobs = list
		options := make([]string, len(jobs))
		for i, job := range jobs {
			options[i] = fmt.Sprintf("%s - %s", job.OccCode, job.OccTitle)
		}
		jobSelect.Options = options
		jobSelect.Refresh()
		if len(options) > 0 {
			jobSelect.SetSelected(options[0])
		}
		update()
	}

	jobState.OnChanged = func(string) { loadJobs() }
	compareState.OnChanged = func(string) { update() }
	jobSelect.OnChanged = func(string) { update() }
	savingsSlider.OnChanged = func(value float64) {
		savingsLabel.SetText(fmt.Sprintf("Share of gross wages counted toward target: %.0f%%", value))
		update()
	}
	loadJobs()

	return container.NewVBox(
		widget.NewLabelWithStyle("Decision Analysis: Compare Two States for the Same Technology Career", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("Change the state or savings assumption to see how a specific decision affects the estimated retirement timeline."),
		container.NewHBox(widget.NewLabel("Scenario A state:"), jobState, widget.NewLabel("Scenario B state:"), compareState),
		container.NewHBox(widget.NewLabel("Occupation:"), jobSelect),
		savingsLabel, savingsSlider, result,
	)
}

// estimateYearsToDream applies the assignment's career progression to the selected savings assumption.
func estimateYearsToDream(job database.TechJobInfo, target, savingsRate float64) float64 {
	if target <= 0 || savingsRate <= 0 {
		return 0
	}
	p10 := fallbackSalary(job.Pct10, 55000) * savingsRate
	p25 := fallbackSalary(job.Pct25, p10/savingsRate*1.2) * savingsRate
	median := fallbackSalary(job.Median, p25/savingsRate*1.25) * savingsRate
	p75 := fallbackSalary(job.Pct75, median/savingsRate*1.3) * savingsRate

	stages := []struct {
		years  float64
		salary float64
	}{{2, p10}, {7, p25}, {11, median}}
	accumulated := 0.0
	worked := 0.0
	for _, stage := range stages {
		if stage.salary <= 0 {
			continue
		}
		stageTotal := stage.years * stage.salary
		if accumulated+stageTotal >= target {
			return worked + (target-accumulated)/stage.salary
		}
		accumulated += stageTotal
		worked += stage.years
	}
	if p75 <= 0 {
		return 99
	}
	return worked + (target-accumulated)/p75
}

// setRetirementTier applies the colors required by the project instructions.
func setRetirementTier(background *canvas.Rectangle, label *widget.Label, years float64) {
	switch {
	case years < 38:
		background.FillColor = color.NRGBA{R: 144, G: 238, B: 144, A: 255}
		label.SetText("Green: estimated target reached in fewer than 38 working years")
	case years < 43:
		background.FillColor = color.NRGBA{R: 135, G: 206, B: 250, A: 255}
		label.SetText("Blue: estimated target reached in 38 to fewer than 43 working years")
	case years < 50:
		background.FillColor = color.NRGBA{R: 255, G: 238, B: 128, A: 255}
		label.SetText("Yellow: estimated target reached in 43 to fewer than 50 working years")
	default:
		background.FillColor = color.NRGBA{R: 255, G: 165, B: 79, A: 255}
		label.SetText("Orange: estimated target takes 50 or more working years")
	}
	background.Refresh()
}

// fallbackSalary uses a documented estimate when BLS suppresses a percentile value.
func fallbackSalary(value sql.NullFloat64, defaultValue float64) float64 {
	if value.Valid && value.Float64 > 0 {
		return value.Float64
	}
	return defaultValue
}

// formatCurrency displays unavailable BLS values without treating them as zero.
func formatCurrency(value sql.NullFloat64) string {
	if !value.Valid {
		return "Suppressed / N/A"
	}
	return fmt.Sprintf("$%.0f", value.Float64)
}

// formatInteger adds grouping separators to employment estimates.
func formatInteger(value int64) string {
	return fmt.Sprintf("%d", value)
}
