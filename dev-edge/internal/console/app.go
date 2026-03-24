package console

import (
	"context"
	"fmt"
	"strings"
	"time"

	consoleRuntime "dev-edge/internal/runtime"
	"dev-edge/internal/supervisor"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// App renders a lightweight terminal dashboard for Dev Edge state.
type App struct {
	runtime         *consoleRuntime.Runtime
	refreshInterval time.Duration

	app       *tview.Application
	pages     *tview.Pages
	helpModal *tview.Modal

	processTable *tview.Table
	summaryView  *tview.TextView
	routeTable   *tview.Table
	detailView   *tview.TextView
	logView      *tview.TextView
	footerView   *tview.TextView

	focusIndex      int
	helpVisible     bool
	selectedProcess int
	selectedRoute   int
	detailMode      detailMode
	snapshot        consoleRuntime.Snapshot
}

type detailMode string

const (
	detailModeProcess detailMode = "process"
	detailModeRoute   detailMode = "route"
)

// New creates a terminal dashboard bound to one runtime collector.
func New(runtime *consoleRuntime.Runtime, refreshInterval time.Duration) *App {
	app := &App{
		runtime:         runtime,
		refreshInterval: refreshInterval,
		app:             tview.NewApplication(),
		pages:           tview.NewPages(),
		helpModal:       newHelpModal(),
		processTable:    tview.NewTable(),
		summaryView:     newTextPanel("Summary"),
		routeTable:      tview.NewTable(),
		detailView:      newTextPanel("Details"),
		logView:         newTextPanel("Output"),
		footerView:      newTextPanel("Keys"),
		selectedProcess: 0,
		selectedRoute:   0,
		detailMode:      detailModeProcess,
	}

	app.configureViews()
	return app
}

// Run starts the TUI event loop.
func (a *App) Run() error {
	root := a.layout()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer a.closeRuntime()

	a.pages.AddPage("main", root, true, true)
	a.pages.AddPage("help", a.helpModal, true, false)
	a.render(a.runtime.Refresh(ctx))
	go a.poll(ctx)

	return a.app.SetRoot(a.pages, true).SetFocus(a.processTable).Run()
}

func (a *App) configureViews() {
	a.processTable.
		SetBorders(false).
		SetSelectable(true, false).
		SetSeparator(' ')

	a.processTable.SetBorder(true).SetTitle("Processes")
	a.processTable.SetSelectionChangedFunc(func(row int, _ int) {
		if row == 0 {
			return
		}

		a.selectedProcess = row - 1
		a.detailMode = detailModeProcess
		a.renderDetails()
	})

	a.routeTable.
		SetBorders(false).
		SetSelectable(true, false).
		SetSeparator(' ')

	a.routeTable.SetBorder(true).SetTitle("Routes")
	a.routeTable.SetSelectionChangedFunc(func(row int, _ int) {
		if row == 0 {
			return
		}

		a.selectedRoute = row - 1
		a.detailMode = detailModeRoute
		a.renderDetails()
	})

	a.logView.SetScrollable(true)
	a.logView.SetWrap(false)

	a.footerView.SetBorder(false)
	a.footerView.SetTextAlign(tview.AlignCenter)
	a.footerView.SetText("[yellow]s[-] start set  [yellow]x[-] stop set  [yellow]R[-] restart set  [yellow]r[-] refresh  [yellow]h[-] help  [yellow]q[-] quit  [yellow]tab[-] focus")

	a.helpModal.SetDoneFunc(func(_ int, _ string) {
		a.hideHelp()
	})

	a.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if a.helpVisible {
			switch event.Key() {
			case tcell.KeyEscape:
				a.hideHelp()
				return nil
			}

			switch event.Rune() {
			case 'q', 'h', '?':
				a.hideHelp()
				return nil
			}

			return event
		}

		switch event.Key() {
		case tcell.KeyCtrlC:
			go a.shutdownAndStop()
			return nil
		case tcell.KeyTAB:
			a.toggleFocus()
			return nil
		}

		switch event.Rune() {
		case 'q':
			go a.shutdownAndStop()
			return nil
		case 'r':
			go a.refreshNow()
			return nil
		case 's':
			go a.runGatewayAction(func() error {
				return a.runtime.StartGateway()
			})
			return nil
		case 'x':
			go a.runGatewayAction(func() error {
				return a.stopGateway()
			})
			return nil
		case 'R':
			go a.runGatewayAction(func() error {
				return a.restartGateway()
			})
			return nil
		case 'h', '?':
			a.showHelp()
			return nil
		}

		return event
	})
}

func (a *App) layout() tview.Primitive {
	top := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(a.processTable, 0, 1, true).
		AddItem(a.routeTable, 0, 2, false).
		AddItem(a.detailView, 0, 3, false)

	root := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(a.summaryView, 11, 0, false).
		AddItem(top, 0, 4, true).
		AddItem(a.logView, 0, 2, false).
		AddItem(a.footerView, 1, 0, false)

	return root
}

func (a *App) poll(ctx context.Context) {
	ticker := time.NewTicker(a.refreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			snapshot := a.runtime.RefreshQuiet(ctx)
			// tview expects UI mutations on its own event loop, so background probes enqueue redraws.
			a.app.QueueUpdateDraw(func() {
				a.render(snapshot)
			})
		}
	}
}

func (a *App) refreshNow() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	snapshot := a.runtime.Refresh(ctx)
	a.app.QueueUpdateDraw(func() {
		a.render(snapshot)
	})
}

func (a *App) toggleFocus() {
	focusables := a.focusables()
	a.focusIndex = (a.focusIndex + 1) % len(focusables)
	switch a.focusIndex {
	case 0:
		a.detailMode = detailModeProcess
	case 1:
		a.detailMode = detailModeRoute
	}
	a.renderDetails()
	a.app.SetFocus(focusables[a.focusIndex])
}

func (a *App) showHelp() {
	a.helpVisible = true
	a.pages.ShowPage("help")
	a.app.SetFocus(a.helpModal)
}

func (a *App) hideHelp() {
	a.helpVisible = false
	a.pages.HidePage("help")
	a.app.SetFocus(a.focusables()[a.focusIndex])
}

func (a *App) runGatewayAction(action func() error) {
	_ = action()
	a.refreshNow()
}

func (a *App) stopGateway() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return a.runtime.StopGateway(ctx)
}

func (a *App) restartGateway() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return a.runtime.RestartGateway(ctx)
}

func (a *App) shutdownAndStop() {
	a.closeRuntime()
	a.app.Stop()
}

func (a *App) closeRuntime() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = a.runtime.Close(ctx)
}

func (a *App) focusables() []tview.Primitive {
	return []tview.Primitive{a.processTable, a.routeTable, a.logView}
}

func (a *App) render(snapshot consoleRuntime.Snapshot) {
	a.snapshot = snapshot
	if a.selectedProcess >= len(snapshot.Processes) {
		a.selectedProcess = len(snapshot.Processes) - 1
	}
	if a.selectedProcess < 0 {
		a.selectedProcess = 0
	}
	if a.selectedRoute >= len(snapshot.Routes) {
		a.selectedRoute = len(snapshot.Routes) - 1
	}
	if a.selectedRoute < 0 {
		a.selectedRoute = 0
	}

	a.renderSummary()
	a.renderProcesses()
	a.renderRoutes()
	a.renderDetails()
	a.renderLogs()
}

func (a *App) renderSummary() {
	var builder strings.Builder

	fmt.Fprintf(&builder, "[yellow]Config[-] %s\n", a.snapshot.ConfigPath)
	if a.snapshot.ManageDemo {
		fmt.Fprintf(&builder, "[yellow]Mode[-] demo stack\n")
	} else {
		fmt.Fprintf(&builder, "[yellow]Mode[-] gateway only (use [yellow]-demo[-] for bundled apps)\n")
	}
	fmt.Fprintf(
		&builder,
		"[yellow]Managed[-] [%s]%s[-]",
		serviceStatusTag(string(a.snapshot.Service.Status)),
		strings.ToUpper(string(a.snapshot.Service.Status)),
	)
	if !a.snapshot.Service.StartedAt.IsZero() {
		fmt.Fprintf(&builder, "  [yellow]Started[-] %s", a.snapshot.Service.StartedAt.Format("15:04:05"))
	}
	if a.snapshot.Service.LastError != "" {
		fmt.Fprintf(&builder, "  [red]Error[-] %s", a.snapshot.Service.LastError)
	}
	builder.WriteString("\n")
	if len(a.snapshot.Processes) > 0 {
		fmt.Fprintf(&builder, "[yellow]Managed Processes[-] %s\n", formatProcessStates(a.snapshot.Processes))
	}

	if a.snapshot.LoadError != "" {
		fmt.Fprintf(&builder, "[red]Config error[-] %s\n", a.snapshot.LoadError)
	} else {
		fmt.Fprintf(
			&builder,
			"[yellow]Listen[-] %s  [yellow]Generated[-] %s\n",
			emptyFallback(a.snapshot.Listen, "-"),
			a.snapshot.GeneratedAt.Format("15:04:05"),
		)
		fmt.Fprintf(
			&builder,
			"[yellow]Upstream Probes[-] %d  [green]Up[-] %d  [orange]Degraded[-] %d  [red]Down[-] %d\n",
			len(a.snapshot.Routes),
			a.snapshot.RoutesUp,
			a.snapshot.RoutesWarn,
			a.snapshot.RoutesDown,
		)
		fmt.Fprintf(
			&builder,
			"[yellow]Gateway Request[-] [%s]%s[-]  [yellow]URL[-] %s  [yellow]Code[-] %s\n",
			statusTag(a.snapshot.Gateway.Status),
			strings.ToUpper(string(a.snapshot.Gateway.Status)),
			emptyFallback(a.snapshot.Gateway.URL, "-"),
			gatewayStatusCodeText(a.snapshot.Gateway),
		)
		if a.snapshot.Gateway.LastError != "" {
			fmt.Fprintf(&builder, "[red]Gateway Error[-] %s\n", a.snapshot.Gateway.LastError)
		}
		if !a.snapshot.ManageDemo {
			fmt.Fprintf(&builder, "[yellow]Hint[-] The console is only managing dev-edge. Upstream probes reflect external targets and can stay DOWN until you start them outside the console.\n")
		}
	}

	switch {
	case a.snapshot.DoctorError != "":
		fmt.Fprintf(&builder, "[red]TLS[-] %s", a.snapshot.DoctorError)
	case a.snapshot.TLS.TLSEnabled:
		fmt.Fprintf(
			&builder,
			"[green]TLS[-] enabled  [yellow]cert[-] %s  [yellow]redirect[-] %s",
			emptyFallback(a.snapshot.TLS.CertFile, "-"),
			emptyFallback(a.snapshot.TLS.RedirectHTTPListen, "-"),
		)
	default:
		fmt.Fprintf(&builder, "[yellow]TLS[-] disabled")
	}

	a.summaryView.SetText(builder.String())
}

func (a *App) renderRoutes() {
	a.routeTable.Clear()

	headers := []string{"Path", "Status", "Code", "Target"}
	for column, header := range headers {
		a.routeTable.SetCell(0, column, tview.NewTableCell(header).
			SetSelectable(false).
			SetTextColor(tcell.ColorYellow).
			SetAttributes(tcell.AttrBold))
	}

	for index, route := range a.snapshot.Routes {
		row := index + 1

		a.routeTable.SetCell(row, 0, tview.NewTableCell(route.PathPrefix))
		a.routeTable.SetCell(row, 1, tview.NewTableCell(strings.ToUpper(string(route.Status))).SetTextColor(statusColor(route.Status)))
		a.routeTable.SetCell(row, 2, tview.NewTableCell(statusCodeText(route)))
		a.routeTable.SetCell(row, 3, tview.NewTableCell(route.Target))
	}

	if len(a.snapshot.Routes) == 0 {
		a.routeTable.SetCell(1, 0, tview.NewTableCell("No routes").SetSelectable(false))
		return
	}

	a.routeTable.Select(a.selectedRoute+1, 0)
}

func (a *App) renderProcesses() {
	a.processTable.Clear()

	headers := []string{"Name", "Status"}
	for column, header := range headers {
		a.processTable.SetCell(0, column, tview.NewTableCell(header).
			SetSelectable(false).
			SetTextColor(tcell.ColorYellow).
			SetAttributes(tcell.AttrBold))
	}

	for index, process := range a.snapshot.Processes {
		row := index + 1
		a.processTable.SetCell(row, 0, tview.NewTableCell(process.Name))
		a.processTable.SetCell(
			row,
			1,
			tview.NewTableCell(strings.ToUpper(string(process.State.Status))).SetTextColor(serviceStatusColor(string(process.State.Status))),
		)
	}

	if len(a.snapshot.Processes) == 0 {
		a.processTable.SetCell(1, 0, tview.NewTableCell("No managed services").SetSelectable(false))
		return
	}

	a.processTable.Select(a.selectedProcess+1, 0)
}

func (a *App) renderDetails() {
	switch a.detailMode {
	case detailModeProcess:
		a.renderProcessDetails()
	default:
		a.renderRouteDetails()
	}
}

func (a *App) renderProcessDetails() {
	if len(a.snapshot.Processes) == 0 {
		a.detailView.SetText("No managed services configured.")
		return
	}

	process := a.snapshot.Processes[a.selectedProcess]
	var builder strings.Builder

	fmt.Fprintf(&builder, "[yellow]Process[-] %s\n", process.Name)
	fmt.Fprintf(&builder, "[yellow]Status[-] [%s]%s[-]\n", serviceStatusTag(string(process.State.Status)), strings.ToUpper(string(process.State.Status)))
	if !process.State.StartedAt.IsZero() {
		fmt.Fprintf(&builder, "[yellow]Started[-] %s\n", process.State.StartedAt.Format("15:04:05"))
	}
	if !process.State.StoppedAt.IsZero() {
		fmt.Fprintf(&builder, "[yellow]Stopped[-] %s\n", process.State.StoppedAt.Format("15:04:05"))
	}
	if process.State.LastError != "" {
		fmt.Fprintf(&builder, "[red]Last Error[-] %s\n", process.State.LastError)
	}

	builder.WriteString("\n[yellow]Control Model[-]\n")
	if a.snapshot.ManageDemo {
		builder.WriteString("The start/stop/restart keys control the full managed demo set.\n")
		builder.WriteString("Use this panel to see which service is lagging or failed.\n")
	} else {
		builder.WriteString("Only dev-edge is managed in this session.\n")
		builder.WriteString("Use -demo if you also want demo-web, demo-api, and demo-auth.\n")
	}

	a.detailView.SetText(builder.String())
}

func (a *App) renderRouteDetails() {
	if a.snapshot.LoadError != "" {
		a.detailView.SetText("[red]Config could not be loaded.[-]\n\nFix the JSON or the referenced TLS files and refresh the console.")
		return
	}

	if len(a.snapshot.Routes) == 0 {
		a.detailView.SetText("No routes configured.")
		return
	}

	route := a.snapshot.Routes[a.selectedRoute]
	var builder strings.Builder

	fmt.Fprintf(&builder, "[yellow]Path Prefix[-] %s\n", route.PathPrefix)
	fmt.Fprintf(&builder, "[yellow]Target[-] %s\n", route.Target)
	fmt.Fprintf(&builder, "[yellow]Probe URL[-] %s\n", route.ProbeURL)
	fmt.Fprintf(&builder, "[yellow]Strip Prefix[-] %t\n", route.StripPrefix)
	fmt.Fprintf(&builder, "[yellow]Status[-] [%s]%s[-]\n", statusTag(route.Status), strings.ToUpper(string(route.Status)))

	if route.StatusCode != 0 {
		fmt.Fprintf(&builder, "[yellow]HTTP Status[-] %d\n", route.StatusCode)
	}
	if route.LastChecked.IsZero() {
		fmt.Fprintf(&builder, "[yellow]Last Checked[-] -\n")
	} else {
		fmt.Fprintf(&builder, "[yellow]Last Checked[-] %s\n", route.LastChecked.Format("15:04:05"))
	}
	if route.Latency > 0 {
		fmt.Fprintf(&builder, "[yellow]Latency[-] %s\n", route.Latency.Round(time.Millisecond))
	}
	if route.LastError != "" {
		fmt.Fprintf(&builder, "[red]Route Error[-] %s\n", route.LastError)
	}

	builder.WriteString("\n[yellow]TLS[-]\n")
	switch {
	case a.snapshot.DoctorError != "":
		fmt.Fprintf(&builder, "[red]%s[-]\n", a.snapshot.DoctorError)
	case !a.snapshot.TLS.TLSEnabled:
		builder.WriteString("disabled\n")
	default:
		fmt.Fprintf(&builder, "cert %s\n", a.snapshot.TLS.CertFile)
		fmt.Fprintf(&builder, "key %s\n", a.snapshot.TLS.KeyFile)
		fmt.Fprintf(&builder, "redirect %s\n", emptyFallback(a.snapshot.TLS.RedirectHTTPListen, "-"))
		if a.snapshot.TLS.Certificate != nil {
			fmt.Fprintf(&builder, "subject %s\n", a.snapshot.TLS.Certificate.Subject)
			fmt.Fprintf(&builder, "valid to %s\n", a.snapshot.TLS.Certificate.ValidTo.Format("2006-01-02 15:04"))
		}
		for _, warning := range a.snapshot.TLS.Warnings {
			fmt.Fprintf(&builder, "[orange]%s[-]\n", warning)
		}
	}

	a.detailView.SetText(builder.String())
}

func (a *App) renderLogs() {
	var builder strings.Builder

	if len(a.snapshot.Logs) == 0 {
		builder.WriteString("No console logs yet.")
	} else {
		start := 0
		if len(a.snapshot.Logs) > 18 {
			start = len(a.snapshot.Logs) - 18
		}

		for _, entry := range a.snapshot.Logs[start:] {
			fmt.Fprintf(
				&builder,
				"[%s]%s[-] %s %s\n",
				levelTag(entry.Level),
				entry.Level,
				entry.Time.Format("15:04:05"),
				entry.Message,
			)
		}
	}

	a.logView.SetText(builder.String())
	a.logView.ScrollToEnd()
}

func newTextPanel(title string) *tview.TextView {
	view := tview.NewTextView()
	view.SetDynamicColors(true)
	view.SetBorder(true)
	view.SetTitle(title)
	return view
}

func newHelpModal() *tview.Modal {
	return tview.NewModal().
		SetText(
			"Dev Edge Console\n\n" +
				"s: start the managed set\n" +
				"x: stop the managed set\n" +
				"R: restart the managed set\n" +
				"q: quit (stops managed services first)\n" +
				"r: refresh immediately\n" +
				"h or ?: open help\n" +
				"tab: switch focus between processes, routes, and logs\n" +
				"arrow keys: move through the focused table\n" +
				"\n" +
				"Use -demo to manage the bundled sample upstreams too.\n" +
				"esc: close help",
		).
		AddButtons([]string{"Close"})
}

func emptyFallback(value string, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}

func statusCodeText(route consoleRuntime.RouteState) string {
	if route.StatusCode == 0 {
		return "-"
	}

	return fmt.Sprintf("%d", route.StatusCode)
}

func gatewayStatusCodeText(gateway consoleRuntime.GatewayState) string {
	if gateway.StatusCode == 0 {
		return "-"
	}

	return fmt.Sprintf("%d", gateway.StatusCode)
}

func statusColor(status consoleRuntime.Status) tcell.Color {
	switch status {
	case consoleRuntime.StatusUp:
		return tcell.ColorGreen
	case consoleRuntime.StatusDegraded:
		return tcell.ColorOrange
	case consoleRuntime.StatusDown:
		return tcell.ColorRed
	default:
		return tcell.ColorGray
	}
}

func statusTag(status consoleRuntime.Status) string {
	switch status {
	case consoleRuntime.StatusUp:
		return "green"
	case consoleRuntime.StatusDegraded:
		return "orange"
	case consoleRuntime.StatusDown:
		return "red"
	default:
		return "gray"
	}
}

func levelTag(level string) string {
	switch level {
	case "INFO":
		return "green"
	case "WARN":
		return "orange"
	case "ERROR":
		return "red"
	default:
		return "gray"
	}
}

func serviceStatusTag(status string) string {
	switch status {
	case "running":
		return "green"
	case "starting", "stopping":
		return "yellow"
	case "failed":
		return "red"
	default:
		return "gray"
	}
}

func serviceStatusColor(status string) tcell.Color {
	switch status {
	case "running":
		return tcell.ColorGreen
	case "starting", "stopping":
		return tcell.ColorYellow
	case "failed":
		return tcell.ColorRed
	default:
		return tcell.ColorGray
	}
}

func formatProcessStates(processes []supervisor.ProcessState) string {
	parts := make([]string, 0, len(processes))
	for _, process := range processes {
		parts = append(
			parts,
			fmt.Sprintf("[%s]%s=%s[-]", serviceStatusTag(string(process.State.Status)), process.Name, strings.ToUpper(string(process.State.Status))),
		)
	}

	return strings.Join(parts, "  ")
}
