package GUIFiles

import (
	"MichaelMylettComp415Project4/databaseFiles"
	"database/sql"
	_ "embed"
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/bytemystery-com/colorlabel" //had to look up the colorlabel import
)

///go:embed Demo.db
//var database []byte

var (
	databaseFile                   *sql.DB
	stateLookup                    map[string]databaseFiles.StateOption
	jobsThatPayWellList            []databaseFiles.TechJob
	dreamTabJobs                   []databaseFiles.TechJob
	houseTabJobs                   []databaseFiles.TechJob
	jobsThatPayWellTab             *widget.Entry
	yearsToAchieveDream            *widget.Entry
	jobsWhereMedianHouseAffordable *widget.Entry
)

func StartupGUI(db *sql.DB) {
	databaseFile = db
	mainWindow := buildGUI(databaseFile)
	mainWindow.ShowAndRun()
}

func buildGUI(db *sql.DB) fyne.Window { // originally just databaseFile in parameters, but that caused problems whereas this works
	databaseFile = db
	stateRows, err := databaseFiles.ListStates(databaseFile) //this first 'paragraph' was written by me with minor AI/internet assistance
	states := []string{}
	stateLookup = map[string]databaseFiles.StateOption{}
	if err == nil {
		for _, s := range stateRows {
			states = append(states, s.DisplayName)
			stateLookup[s.DisplayName] = s
		}
	}

	guiAPP := app.New()
	mainWindow := guiAPP.NewWindow("Project 5 GUI")

	tabs := container.NewAppTabs( //looked up how to do this tab setup like this but wrote myself
		container.NewTabItem("JobsThatPayWell", makeJobsThatPayWellTab(states)),
		container.NewTabItem("YearsToAmericanDream", makeYearsToAchieveDreamTab(states)),
		container.NewTabItem("JobsWhereMedianHouseAffordable", makeJobsWhereMedianHouseAffordableTab(states)))
	tabs.SetTabLocation(container.TabLocationTop)
	mainWindow.SetContent(tabs)
	mainWindow.Resize(fyne.NewSize(1900, 1080))
	return mainWindow
}

func makeJobsThatPayWellTab(states []string) fyne.CanvasObject {
	directions := widget.NewLabel("Choose a state and input a minimum median salary")
	directions.Alignment = fyne.TextAlignCenter
	directions.TextStyle = fyne.TextStyle{Bold: true}

	var stateSelector *widget.Select
	salaryInput := widget.NewEntry()
	salaryInput.SetPlaceHolder("Input minimum median salary here")
	var jobList *widget.List

	detailsPanel := container.New(layout.NewVBoxLayout())
	jobsPanel := container.New(layout.NewVBoxLayout())
	entryPanel := container.New(layout.NewVBoxLayout())
	twoYearPanel := container.New(layout.NewVBoxLayout())
	medianPanel := container.New(layout.NewVBoxLayout())
	seniorPanel := container.New(layout.NewVBoxLayout())
	topPanel := container.New(layout.NewVBoxLayout())

	jobsPanel.Add(widget.NewLabel("Total jobs in your state"))
	jobsCountDisplay := widget.NewEntry()
	jobsCountDisplay.MultiLine = true
	jobsPanel.Add(jobsCountDisplay)
	detailsPanel.Add(jobsPanel)

	entryPanel.Add(widget.NewLabel("Entry-Level Salary"))
	entrySalaryDisplay := widget.NewEntry()
	entrySalaryDisplay.MultiLine = true
	entryPanel.Add(entrySalaryDisplay)
	detailsPanel.Add(entryPanel)

	twoYearPanel.Add(widget.NewLabel("Salary After 2 Years"))
	twoYearSalaryDisplay := widget.NewEntry()
	twoYearSalaryDisplay.MultiLine = true
	twoYearPanel.Add(twoYearSalaryDisplay)
	detailsPanel.Add(twoYearPanel)

	medianPanel.Add(widget.NewLabel("Median Salary"))
	medianSalaryDisplay := colorlabel.NewColorLabel( //had to find documentation for this
		"Median salary will appear here",
		color.NRGBA{R: 100, G: 255, B: 100, A: 255},
		color.NRGBA{R: 100, G: 200, B: 100, A: 255},
		1.0,
	)
	medianSalaryDisplay.SetTextStyle(&fyne.TextStyle{Bold: true})
	medianPanel.Add(medianSalaryDisplay)
	detailsPanel.Add(medianPanel)

	seniorPanel.Add(widget.NewLabel("Senior People"))
	seniorSalaryDisplay := widget.NewEntry()
	seniorSalaryDisplay.MultiLine = true
	seniorPanel.Add(seniorSalaryDisplay)
	detailsPanel.Add(seniorPanel)

	topPanel.Add(widget.NewLabel("Top Earners"))
	topSalaryDisplay := widget.NewEntry()
	topSalaryDisplay.MultiLine = true
	topPanel.Add(topSalaryDisplay)
	detailsPanel.Add(topPanel)

	refreshJobs := func() {
		selectedState, existsInMap := stateLookup[stateSelector.Selected] //represents whether selected item is a key in the map defined towards top of file
		if !existsInMap {
			return
		}
		clean := strings.NewReplacer("$", "", ",", "", " ", "").Replace(salaryInput.Text)
		minSalary, _ := strconv.ParseFloat(clean, 64)

		jobs, err := databaseFiles.GetTechJobsForState(databaseFile, selectedState.Code)
		if err != nil {
			return
		}
		jobsThatPayWellList = nil
		for _, job := range jobs {
			if job.Median > 0 && job.Median >= minSalary {
				jobsThatPayWellList = append(jobsThatPayWellList, job)
			}
		}
		jobList.Refresh()
		jobList.UnselectAll()
	}
	jobList = widget.NewList(
		func() int { return len(jobsThatPayWellList) },
		func() fyne.CanvasObject { return widget.NewLabel("Placeholder") },
		func(i widget.ListItemID, item fyne.CanvasObject) {
			job := jobsThatPayWellList[i]
			item.(*widget.Label).SetText(fmt.Sprintf("%s - %s", job.OccCode, job.OccTitle))
		},
	)
	jobList.OnSelected = func(i widget.ListItemID) {
		job := jobsThatPayWellList[i]
		jobsCountDisplay.SetText(job.TotEmp)
		entrySalaryDisplay.SetText(job.Pct10Raw)
		twoYearSalaryDisplay.SetText(job.Pct25Raw)
		medianSalaryDisplay.SetText(job.MedRaw)
		seniorSalaryDisplay.SetText(job.Pct75Raw)
		topSalaryDisplay.SetText(job.Pct90Raw)
	}

	stateSelector = widget.NewSelect(states, func(string) { refreshJobs() }) //refreshes jobs when state selected
	filterButton := widget.NewButton("Filter Jobs", refreshJobs)
	if len(states) > 0 {
		stateSelector.SetSelected(states[0])
	}

	selectorPanel := container.NewVBox(directions, stateSelector, salaryInput, filterButton)
	return container.NewBorder(selectorPanel, nil, nil, container.NewVScroll(detailsPanel), jobList)
}

func makeYearsToAchieveDreamTab(states []string) fyne.CanvasObject {
	directions := widget.NewLabel("Choose a state and a tech job to see how many years it would take you to reach the American Dream")
	directions.Alignment = fyne.TextAlignCenter
	directions.TextStyle = fyne.TextStyle{Bold: true}

	targetDisplay := widget.NewEntry()

	yearsDisplay := colorlabel.NewColorLabel(
		"Years needed",
		color.NRGBA{R: 50, G: 50, B: 50, A: 255},
		color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		1.0,
	)
	yearsDisplay.SetTextStyle(&fyne.TextStyle{Bold: true})

	var stateSelector *widget.Select
	var jobSelector *widget.Select
	jobSelector = widget.NewSelect(nil, func(string) {
		selectedState, existsInMap := stateLookup[stateSelector.Selected]
		if !existsInMap {
			return
		}
		target, err := databaseFiles.GetAmericanDreamDollars(databaseFile, selectedState.DreamName)
		if err != nil {
			targetDisplay.SetText("Not found")
			return
		}
		targetDisplay.SetText(fmt.Sprintf("$%.0f", target))

		//var jobSelector *widget.Select
		idx := jobSelector.SelectedIndex()
		if idx < 0 || idx >= len(dreamTabJobs) {
			return
		}
		job := dreamTabJobs[idx]
		if job.Pct10 <= 0 || job.Median <= 0 || job.Pct75 <= 0 {
			yearsDisplay.SetBackgroundColor(color.NRGBA{R: 60, G: 30, B: 0, A: 255})
			yearsDisplay.SetText("Can't calculate due to *'s.")
			return
		}

		var total float64
		years := 100
		for yr := 1; yr <= 100; yr++ {
			if yr <= 2 {
				total += job.Pct10
			} else if yr <= 9 {
				total += job.Pct25
			} else if yr <= 20 {
				total += job.Median
			} else {
				total += job.Pct75
			}
			if total >= target {
				years = yr
				break
			}
		}

		fg := color.NRGBA{R: 100, G: 50, B: 0, A: 255}
		bg := color.NRGBA{R: 255, G: 200, B: 100, A: 255}
		if years < 38 {
			fg = color.NRGBA{R: 50, G: 100, B: 50, A: 255}
			bg = color.NRGBA{R: 200, G: 255, B: 200, A: 255}
		} else if years < 43 { //conflicting directions for assignment? it says this should be blue and then it should be yellow
			fg = color.NRGBA{R: 50, G: 50, B: 100, A: 255}
			bg = color.NRGBA{R: 200, G: 200, B: 255, A: 255}
		} else if years < 46 { //it's a typo on the assignment I figured it out
			fg = color.NRGBA{R: 100, G: 70, B: 0, A: 255}
			bg = color.NRGBA{R: 255, G: 255, B: 50, A: 255}
		}
		yearsDisplay.SetTextColor(fg)
		yearsDisplay.SetBackgroundColor(bg)
		yearsDisplay.SetText(fmt.Sprintf("%d years (if you started working after undergrad, you'd be age %d)", years, 22+years))
	})

	stateSelector = widget.NewSelect(states, func(selected string) {
		selectedState, existsInMap := stateLookup[selected]
		if !existsInMap {
			return
		}
		jobs, err := databaseFiles.GetTechJobsForState(databaseFile, selectedState.Code)
		if err != nil {
			return
		}
		dreamTabJobs = jobs
		fullJobDesc := []string{}
		for _, j := range jobs {
			fullJobDesc = append(fullJobDesc, j.OccCode+" - "+j.OccTitle)
		}
		jobSelector.Options = fullJobDesc
		jobSelector.Refresh()
		if len(fullJobDesc) > 0 {
			jobSelector.SetSelected(fullJobDesc[0])
		}
	})

	if len(states) > 0 {
		stateSelector.SetSelected(states[0])
	}

	detailsPanel := container.NewVBox(
		directions,
		widget.NewLabel("State"),
		stateSelector,
		widget.NewLabel("Tech Job"),
		jobSelector,
		widget.NewLabel("Visual Capitalist American Dream Target"),
		targetDisplay,
		widget.NewLabel("Working years required"),
		yearsDisplay,
		widget.NewLabel("Green: under 38 yrs (before 60) | Blue: under 43 yrs (before 65) | Yellow: under 46 yrs (before 68) | Orange: 50+ yrs (age 72+)"),
	)
	return container.NewVScroll(detailsPanel)
}

func makeJobsWhereMedianHouseAffordableTab(states []string) fyne.CanvasObject {
	directions := widget.NewLabel("Choose a state, minimum job count in that state, and median house price (affordable when house price <= 3.5x median salary)")
	directions.Alignment = fyne.TextAlignCenter
	directions.TextStyle = fyne.TextStyle{Bold: true}

	minJobsInput := widget.NewEntry()
	minJobsInput.SetText("500")
	minJobsInput.SetPlaceHolder("Minimum jobs in state (TOT_EMP, e.g., 500)")

	medianHouseDisplay := widget.NewEntry()

	jobList := widget.NewList(
		func() int { return len(houseTabJobs) },
		func() fyne.CanvasObject { return widget.NewLabel("Placeholder") },
		func(i widget.ListItemID, item fyne.CanvasObject) {
			j := houseTabJobs[i]
			item.(*widget.Label).SetText(fmt.Sprintf("%s - %s (Jobs: %s | Median: $%.0f | Max Affordable Housing Price: $%.0f)", j.OccCode, j.OccTitle, j.TotEmp, j.Median, j.Median*3.5))
		},
	)

	var stateSelector *widget.Select
	filterButton := widget.NewButton("Filter Jobs With Affordable Housing", func() {
		selectedState, existsInMap := stateLookup[stateSelector.Selected]
		if !existsInMap {
			return
		}
		cleanJobs := strings.NewReplacer(",", "", " ", "").Replace(minJobsInput.Text)
		minJobs, _ := strconv.ParseFloat(cleanJobs, 64)

		housePrice, err := databaseFiles.GetMedianHousePriceForState(databaseFile, selectedState.DisplayName)
		if err != nil || housePrice <= 0 {
			medianHouseDisplay.SetText("Median house price not found for " + selectedState.DisplayName)
			houseTabJobs = nil
			jobList.Refresh()
			return
		}
		medianHouseDisplay.SetText(fmt.Sprintf("$%.0f", housePrice))

		jobs, err := databaseFiles.GetTechJobsForState(databaseFile, selectedState.Code)
		if err != nil {
			return
		}
		houseTabJobs = nil
		for _, job := range jobs {
			cleanEmp := strings.NewReplacer(",", "", " ", "").Replace(job.TotEmp)
			empCount, empErr := strconv.ParseFloat(cleanEmp, 64)
			if empErr == nil && empCount >= minJobs && job.Median > 0 && housePrice <= job.Median*3.5 {
				houseTabJobs = append(houseTabJobs, job)
			}
		}
		jobList.Refresh()
		jobList.UnselectAll()
	})

	stateSelector = widget.NewSelect(states, func(string) {
		filterButton.OnTapped()
	})
	if len(states) > 0 {
		stateSelector.SetSelected(states[0])
	}

	selectorPanel := container.NewVBox(
		directions,
		widget.NewLabel("State"),
		stateSelector,
		widget.NewLabel("Minimum Jobs in State"),
		minJobsInput,
		widget.NewLabel("Median House Price"),
		medianHouseDisplay,
		filterButton,
	)
	return container.NewBorder(selectorPanel, nil, nil, nil, jobList)
}
